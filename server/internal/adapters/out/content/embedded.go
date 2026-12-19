// Package content serves content packs compiled into the binary. A Firestore
// or GCS backed ContentRepo can replace it to add packs without deploys.
package content

import (
	"context"
	"embed"
	"regexp"

	"partygames/internal/domain"
)

//go:embed packs/*.json
var packs embed.FS

var idRe = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)

type Embedded struct{}

func (Embedded) Load(_ context.Context, packID string) ([]byte, error) {
	if !idRe.MatchString(packID) {
		return nil, domain.ErrNotFound
	}
	b, err := packs.ReadFile("packs/" + packID + ".json")
	if err != nil {
		return nil, domain.ErrNotFound
	}
	return b, nil
}
