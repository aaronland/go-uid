package uid

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestYmdProvider(t *testing.T) {

	ctx := context.Background()

	now := time.Now()
	ymd := now.Format("20060102")

	uri := fmt.Sprintf("%s://", YMD_SCHEME)

	pr, err := NewProvider(ctx, uri)

	if err != nil {
		t.Fatalf("Failed to create provider for %s, %v", uri, err)
	}

	id, err := pr.UID(ctx)

	if err != nil {
		t.Fatalf("Failed to create ymd UID, %v", err)
	}

	if id.String() != ymd {
		t.Fatalf("Invalid ID for ymd provider: %s (expected %s)", ymd, id.String())
	}
}

func TestYmdProviderExplicitDate(t *testing.T) {
	ctx := context.Background()
	provider, err := NewProvider(ctx, "ymd://")
	if err != nil {
		t.Fatal(err)
	}

	id, err := provider.UID(ctx, "20240229")
	if err != nil {
		t.Fatal(err)
	}
	if got := id.String(); got != "20240229" {
		t.Errorf("explicit leap day returned %q", got)
	}

	for _, invalid := range []string{"20230229", "2024-02-29", ""} {
		if _, err := provider.UID(ctx, invalid); err == nil {
			t.Errorf("accepted invalid date %q", invalid)
		}
	}
}
