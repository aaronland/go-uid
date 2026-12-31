package uid

import (
	"context"
	"fmt"

	"github.com/oklog/ulid/v2"
)

// ULID_SCHEME is the URI scheme for the ULID provider.
const ULID_SCHEME string = "ulid"

func init() {
	RegisterProvider(context.Background(), ULID_SCHEME, NewULIDProvider)
}

// ULIDProvider generates Universally Unique Lexicographically Sortable Identifiers.
type ULIDProvider struct{}

// NewULIDProvider creates a provider for the ulid:// URI.
func NewULIDProvider(ctx context.Context, uri string) (Provider, error) {
	return &ULIDProvider{}, nil
}

// UID returns a new ULID as a canonical 26-character string.
func (pr *ULIDProvider) UID(ctx context.Context, args ...interface{}) (UID, error) {
	id, err := ulid.New(ulid.Now(), ulid.DefaultEntropy())
	if err != nil {
		return nil, fmt.Errorf("generate ULID: %w", err)
	}

	return NewStringUID(ctx, id.String())
}
