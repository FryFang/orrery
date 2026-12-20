package server

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// socket is the server's end of a WebSocket (RFC 6455) that carries short text
// messages, which is all that Orrery's own page sends.
type socket struct {
	conn   net.Conn
	in     *bufio.Reader
	mu     sync.Mutex // guards writing
	ending sync.Once
	ended  atomic.Bool
}

// maxMessage is the longest message a socket takes.
const maxMessage = 16 << 10

const (
	opText  = 0x1
	opClose = 0x8
	opPing  = 0x9
	opPong  = 0xA
)

var errSocket = errors.New("not a WebSocket message this service takes")

// openSocket turns r into a WebSocket, answering the request itself when it
// cannot. Browsers let every site open WebSockets to any other, so only a page
// of the host that r names may do so.
func openSocket(w http.ResponseWriter, r *http.Request) (*socket, error) {
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin.Host == "" || !strings.EqualFold(origin.Host, r.Host) {
		err = errors.New("only Orrery's own page may do this")
		writeError(w, http.StatusForbidden, err)
		return nil, err
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || r.Header.Get("Sec-WebSocket-Version") != "13" || key == "" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		writeError(w, http.StatusUpgradeRequired, errSocket)
		return nil, errSocket
	}
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return nil, err
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	conn.SetDeadline(time.Now().Add(writeWait))
	if _, err := io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+
		base64.StdEncoding.EncodeToString(sum[:])+"\r\n\r\n"); err != nil {
		conn.Close()
		return nil, err
	}
	return &socket{conn: conn, in: rw.Reader}, nil
}

const writeWait = 5 * time.Second

// read returns the next text message. It fails if none comes within wait, and
// as soon as the socket is closed.
func (s *socket) read(wait time.Duration) ([]byte, error) {
	for {
		s.conn.SetReadDeadline(time.Now().Add(wait))
		if s.ended.Load() {
			return nil, net.ErrClosed
		}
		op, data, err := s.frame()
		if err == nil && s.ended.Load() {
			err = net.ErrClosed
		}
		if err != nil {
			return nil, err
		}
		switch op {
		case opText:
			return data, nil
		case opPing:
			if len(data) > 125 {
				return nil, errSocket
			}
			if err := s.write(opPong, data); err != nil {
				return nil, err
			}
		case opPong:
		case opClose:
			return nil, io.EOF
		default:
			return nil, errSocket
		}
	}
}

// frame takes in one frame.
func (s *socket) frame() (op byte, data []byte, err error) {
	var head [2]byte
	if _, err := io.ReadFull(s.in, head[:]); err != nil {
		return 0, nil, err
	}
	length := uint64(head[1] & 0x7F)
	if length == 126 {
		var long [2]byte
		if _, err := io.ReadFull(s.in, long[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(long[:]))
	}
	// The page's messages come whole, and browsers mask them.
	if whole, masked := head[0]&0xF0 == 0x80, head[1]&0x80 != 0; !whole || !masked || length > maxMessage {
		return 0, nil, errSocket
	}
	var mask [4]byte
	if _, err := io.ReadFull(s.in, mask[:]); err != nil {
		return 0, nil, err
	}
	data = make([]byte, length)
	if _, err := io.ReadFull(s.in, data); err != nil {
		return 0, nil, err
	}
	for i := range data {
		data[i] ^= mask[i%4]
	}
	return head[0] & 0x0F, data, nil
}

// write sends data, which is at most 125 bytes long.
func (s *socket) write(op byte, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conn.SetWriteDeadline(time.Now().Add(writeWait))
	_, err := s.conn.Write(append([]byte{0x80 | op, byte(len(data))}, data...))
	return err
}

// close tells the page why the connection ends, unless it knows already, and
// makes read fail. Whoever reads then calls finish.
func (s *socket) close(code uint16) {
	s.ending.Do(func() {
		s.ended.Store(true)
		s.write(opClose, binary.BigEndian.AppendUint16(nil, code))
		s.conn.SetReadDeadline(time.Now())
	})
}

// finish frees the connection. It first waits a moment for the page to answer,
// because the page could otherwise miss the code.
func (s *socket) finish() {
	s.conn.SetReadDeadline(time.Now().Add(time.Second))
	for {
		op, _, err := s.frame()
		if err != nil {
			// Closing with data unread would take the code back.
			io.Copy(io.Discard, s.in)
		}
		if err != nil || op == opClose {
			break
		}
	}
	s.conn.Close()
}
