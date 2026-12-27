package uid

import (
	"context"
	"slices"
	"testing"
)

func TestSchemes(t *testing.T) {
	schemes := Schemes()
	if !slices.IsSorted(schemes) {
		t.Fatalf("Schemes() returned an unsorted list: %v", schemes)
	}
	for _, scheme := range []string{"null://", "random://", "string://", "ymd://"} {
		if !slices.Contains(schemes, scheme) {
			t.Errorf("missing %q in %v", scheme, schemes)
		}
	}
}

func TestInvalidProviderURI(t *testing.T) {
	ctx := context.Background()
	for _, uri := range []string{"string://%zz", "unknown://", "string://", "string://?string="} {
		if _, err := NewProvider(ctx, uri); err == nil {
			t.Errorf("NewProvider accepted %q", uri)
		}
	}
}

func TestAsInt64(t *testing.T) {
	ctx := context.Background()
	number, err := NewInt64UID(ctx, -42)
	if err != nil {
		t.Fatal(err)
	}
	text, err := NewStringUID(ctx, "-42")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := AsInt64(number); !ok || got != -42 {
		t.Errorf("AsInt64(number) = (%d, %t), want (-42, true)", got, ok)
	}
	if _, ok := AsInt64(text); ok {
		t.Error("AsInt64 accepted a numeric string")
	}
}
