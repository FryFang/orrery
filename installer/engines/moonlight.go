package main

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

// moonlight is a device that pairs with the engine on this PC the way Moonlight
// does, and can then ask it things.
type moonlight struct {
	id     string
	cert   *x509.Certificate
	key    *rsa.PrivateKey
	client *http.Client
}

const (
	plainURL  = "http://127.0.0.1:47989"
	secureURL = "https://127.0.0.1:47984"
)

func newMoonlight() (*moonlight, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "NVIDIA GameStream Client"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(20, 0, 0), SignatureAlgorithm: x509.SHA256WithRSA}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	// The engine shows its own certificate, which a device only learns by
	// pairing. This is a test on one PC, so it is not checked.
	config := &tls.Config{InsecureSkipVerify: true, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	return &moonlight{id: hex.EncodeToString(random(8)), cert: cert, key: key,
		// Without connections to reuse, each request is let in anew.
		client: &http.Client{Timeout: time.Minute, Transport: &http.Transport{TLSClientConfig: config, DisableKeepAlives: true}}}, nil
}

func random(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

// blocks runs AES over each block on its own, as the protocol wants it.
func blocks(key, in []byte, encrypt bool) []byte {
	c, err := aes.NewCipher(key)
	if err != nil {
		panic(err) // the key always has 16 bytes
	}
	out := make([]byte, len(in))
	for i := 0; i+aes.BlockSize <= len(in); i += aes.BlockSize {
		if encrypt {
			c.Encrypt(out[i:], in[i:])
		} else {
			c.Decrypt(out[i:], in[i:])
		}
	}
	return out
}

// pair goes through all of pairing. The engine holds up the first step until
// someone enters pin there.
func (m *moonlight) pair(pin string) error {
	step := func(base, want string, query ...string) ([]byte, error) {
		q := url.Values{"uniqueid": {m.id}, "uuid": {hex.EncodeToString(random(16))}, "devicename": {"test"}, "updateState": {"1"}}
		for i := 0; i < len(query); i += 2 {
			q.Set(query[i], query[i+1])
		}
		res, err := m.client.Get(base + "/pair?" + q.Encode())
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return nil, err
		}
		if !bytes.Contains(body, []byte("<paired>1</paired>")) {
			return nil, fmt.Errorf("pairing was refused at %s: %s", query[0], body)
		}
		if want == "" {
			return nil, nil
		}
		found := regexp.MustCompile("<" + want + ">([0-9A-Fa-f]*)</").FindSubmatch(body)
		if found == nil {
			return nil, fmt.Errorf("pairing got no %s: %s", want, body)
		}
		return hex.DecodeString(string(found[1]))
	}
	salt := random(16)
	own := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: m.cert.Raw})
	if _, err := step(plainURL, "plaincert", "phrase", "getservercert", "salt", hex.EncodeToString(salt), "clientcert", hex.EncodeToString(own)); err != nil {
		return err
	}
	sum := sha256.Sum256(append(salt, pin...))
	key := sum[:16]
	sealed, err := step(plainURL, "challengeresponse", "clientchallenge", hex.EncodeToString(blocks(key, random(16), true)))
	if err != nil {
		return err
	}
	answer := blocks(key, sealed, false)
	if len(answer) < 48 {
		return fmt.Errorf("the engine's answer has %d bytes", len(answer))
	}
	secret := random(16)
	hash := sha256.Sum256(bytes.Join([][]byte{answer[32:48], m.cert.Signature, secret}, nil))
	if _, err := step(plainURL, "pairingsecret", "serverchallengeresp", hex.EncodeToString(blocks(key, hash[:], true))); err != nil {
		return err
	}
	digest := sha256.Sum256(secret)
	sig, err := rsa.SignPKCS1v15(rand.Reader, m.key, crypto.SHA256, digest[:])
	if err != nil {
		return err
	}
	if _, err := step(plainURL, "", "clientpairingsecret", hex.EncodeToString(append(secret, sig...))); err != nil {
		return err
	}
	_, err = step(secureURL, "", "phrase", "pairchallenge")
	return err
}

// apps asks for the list of apps, as Moonlight does when it opens a PC, and
// reports whether the engine let the device have it.
func (m *moonlight) apps() (ok bool, answer string) {
	res, err := m.client.Get(secureURL + "/applist?uniqueid=" + m.id)
	if err != nil {
		return false, err.Error()
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<10))
	if err != nil {
		return false, err.Error()
	}
	return res.StatusCode == http.StatusOK && bytes.Contains(body, []byte(`status_code="200"`)) && bytes.Contains(body, []byte("<AppTitle>")), string(body)
}
