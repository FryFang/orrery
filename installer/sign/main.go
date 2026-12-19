// Sign makes the keys that Orrery trusts and signs releases.
//
//	go run ./installer/sign key release <file>  makes the key for releases
//	go run ./installer/sign key engines <file>  makes the key for the list of
//	                                            tested engines
//	go run ./installer/sign release <x.y.z>     signs dist/OrrerySetup.exe with
//	                                            $ORRERY_RELEASE_KEY
//
// Keep the files with the keys secret.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yulunwang/orrery/core/update"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sign:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 2 && args[0] == "release" {
		return signRelease(args[1])
	}
	if len(args) == 3 && args[0] == "key" && publicKeys[args[1]] != "" {
		return makeKey(publicKeys[args[1]], args[2])
	}
	return errors.New("usage: sign key release|engines <file> | sign release <x.y.z>")
}

// publicKeys is where Orrery has the public half of each key.
var publicKeys = map[string]string{
	"release": filepath.Join("core", "update", "release.pub"),
	"engines": filepath.Join("core", "setup", "engines.pub"),
}

// makeKey writes the secret half to file and the public one into Orrery. It
// replaces neither, because installed copies only trust the key they have.
func makeKey(public, file string) error {
	old, err := os.ReadFile(public)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(old))) > 0 {
		return errors.New("there is a key for this already")
	}
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(base64.StdEncoding.EncodeToString(key.Seed()))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	fmt.Println("The secret key is in", file)
	return os.WriteFile(public, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644)
}

func signRelease(version string) error {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("ORRERY_RELEASE_KEY")))
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("ORRERY_RELEASE_KEY is not a release key")
	}
	key := ed25519.NewKeyFromSeed(seed)
	official, ok := update.Official()
	if !ok || !official.Key.Equal(key.Public()) {
		return errors.New("ORRERY_RELEASE_KEY is not the key this version of Orrery trusts")
	}
	setup, err := os.ReadFile(filepath.Join("dist", update.InstallerName))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(setup)
	descriptor, signature, err := update.Sign(update.Release{Version: version, SHA256: hex.EncodeToString(sum[:])}, key)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join("dist", update.ReleaseName), descriptor, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("dist", update.SignatureName), signature, 0o644)
}
