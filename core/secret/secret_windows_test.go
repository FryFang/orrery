package secret

import (
	"bytes"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	plain := []byte("engine-token-value")
	sealed, err := Protect(plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) {
		t.Fatal("protected data contains the plaintext")
	}
	got, err := Unprotect(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("got %q, want %q", got, plain)
	}
	if _, err := Unprotect([]byte("not a dpapi blob")); err == nil {
		t.Fatal("expected an error for garbage input")
	}
}
