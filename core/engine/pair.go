package engine

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var pinPattern = regexp.MustCompile(`^[0-9]{4}$`)

// PairRequest describes a client waiting to pair.
type PairRequest struct {
	PIN  string `json:"pin"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// Validate checks the request and normalizes the name.
func (r *PairRequest) Validate() (Perm, error) {
	if !pinPattern.MatchString(r.PIN) {
		return 0, errors.New("the PIN must be the 4 digits Moonlight shows")
	}
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" || utf8.RuneCountInString(r.Name) > 64 {
		return 0, errors.New("the name is required and must be at most 64 characters")
	}
	return RolePerm(r.Role)
}

// Pair completes a pending Moonlight pairing and applies the role's
// permissions. The name must not already belong to a paired client.
func Pair(ctx context.Context, a *Admin, r PairRequest) (Client, error) {
	perm, err := r.Validate()
	if err != nil {
		return Client{}, err
	}
	before, err := a.Clients(ctx)
	if err != nil {
		return Client{}, err
	}
	for _, c := range before {
		if c.Name == r.Name {
			return Client{}, fmt.Errorf("a client named %q is already paired", r.Name)
		}
	}
	if err := a.SubmitPIN(ctx, r.PIN, r.Name); err != nil {
		return Client{}, err
	}
	after, err := a.Clients(ctx)
	if err != nil {
		return Client{}, err
	}
	for _, c := range after {
		if c.Name != r.Name {
			continue
		}
		if err := a.SetPerm(ctx, c.UUID, perm); err != nil {
			return c, fmt.Errorf("paired, but setting permissions failed: %w", err)
		}
		c.Perm = perm
		return c, nil
	}
	return Client{}, fmt.Errorf("paired, but the engine does not list a client named %q", r.Name)
}
