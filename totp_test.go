package main

import (
	"testing"
	"time"
)

func TestGenerateCode(t *testing.T) {
	// Base32 of the test text "12345678901234567890" from RFC 6238.
	secret := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

	cases := []struct {
		unix int64
		want string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1234567890, "005924"},
		{2000000000, "279037"},
	}

	for _, c := range cases {
		got, err := GenerateCode(secret, time.Unix(c.unix, 0))
		if err != nil {
			t.Fatalf("time %d: unexpected error: %v", c.unix, err)
		}
		if got != c.want {
			t.Errorf("time %d: got %s, want %s", c.unix, got, c.want)
		}
	}
}

func TestGenerateCodeSpacedSecret(t *testing.T) {
	// Spaces, lower case and padding must not change the code.
	got, err := GenerateCode("gezd gnbv gy3t qojq gezd gnbv gy3t qojq====", time.Unix(59, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "287082" {
		t.Errorf("got %s, want 287082", got)
	}
}

func TestGenerateCodeBadSecret(t *testing.T) {
	if _, err := GenerateCode("not base32!", time.Unix(59, 0)); err == nil {
		t.Error("want an error for a bad secret, got nil")
	}
}
