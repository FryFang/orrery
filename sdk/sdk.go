// Package sdk helps write Orrery add-ons in Go. PROTOCOL.md describes what it
// speaks; add-ons in other languages can follow that directly.
package sdk

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// API is the protocol version this package speaks.
const API = 1

// Request is what Orrery asks an add-on to do.
type Request struct {
	API     int    `json:"api"`
	Command string `json:"command"`
	// Args are the arguments the manifest declares for the command.
	Args   json.RawMessage `json:"args"`
	Device *Device         `json:"device"`
	// DataDir is a directory only this add-on uses, kept between runs.
	DataDir string `json:"dataDir"`
}

// Device is the device to work on. Address is set only when the manifest's
// needs ask for access to the device.
type Device struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Address string `json:"address"`
}

// Handler carries out one command and returns its result, which is sent as
// JSON. It reports what it is doing through progress.
type Handler func(ctx context.Context, req Request, progress func(string)) (any, error)

type message struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	Data any    `json:"data,omitempty"`
}

// Serve reads the request from in, runs its handler and writes the outcome to
// out. The returned error is only for failures to speak the protocol.
func Serve(ctx context.Context, handlers map[string]Handler, in io.Reader, out io.Writer) error {
	enc := json.NewEncoder(out)
	var req Request
	if err := json.NewDecoder(bufio.NewReader(in)).Decode(&req); err != nil {
		return fmt.Errorf("reading the request: %w", err)
	}
	if req.API != API {
		return enc.Encode(message{Type: "error", Text: fmt.Sprintf("unsupported add-on API %d", req.API)})
	}
	handler, ok := handlers[req.Command]
	if !ok {
		return enc.Encode(message{Type: "error", Text: fmt.Sprintf("unknown command %q", req.Command)})
	}
	result, err := handler(ctx, req, func(text string) { enc.Encode(message{Type: "progress", Text: text}) })
	if err != nil {
		return enc.Encode(message{Type: "error", Text: err.Error()})
	}
	return enc.Encode(message{Type: "result", Data: result})
}
