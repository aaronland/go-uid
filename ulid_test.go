package uid

import (
	"context"
	"testing"

	"github.com/oklog/ulid/v2"
)

func TestULIDProvider(t *testing.T) {
	ctx := context.Background()
	pr, err := NewProvider(ctx, "ulid://")
	if err != nil {
		t.Fatal(err)
	}

	var previous string
	for i := 0; i < 2; i++ {
		id, err := pr.UID(ctx)
		if err != nil {
			t.Fatal(err)
		}

		text := id.String()
		parsed, err := ulid.ParseStrict(text)
		if err != nil {
			t.Fatalf("Invalid ULID %q: %v", text, err)
		}
		if parsed.String() != text || id.Value() != text {
			t.Fatalf("Expected the canonical ULID string, got String() = %q, Value() = %v", text, id.Value())
		}
		if text == previous {
			t.Fatalf("Provider returned the same ULID twice: %s", text)
		}
		previous = text
	}
}
