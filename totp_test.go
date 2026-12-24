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
	if _, err := GenerateCode("", time.Unix(59, 0)); err == nil {
		t.Error("want an error for an empty secret, got nil")
	}
	if _, err := GenerateCode("AA", time.Unix(59, 0)); err == nil {
		t.Error("want an error for a 1-byte secret, got nil")
	}
}

func TestGenerateCodeWhitespaceSecret(t *testing.T) {
	// Tabs and newlines from a paste must not change the code either.
	got, err := GenerateCode("GEZD\tGNBV\nGY3T QOJQ\r\nGEZD GNBV GY3T QOJQ", time.Unix(59, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "287082" {
		t.Errorf("got %s, want 287082", got)
	}
}

func TestSecondsLeft(t *testing.T) {
	cases := []struct {
		unix int64
		want int
	}{
		{-1, 1},
		{0, 30},
		{29, 1},
		{30, 30},
		{59, 1},
	}
	for _, c := range cases {
		if got := SecondsLeft(time.Unix(c.unix, 0)); got != c.want {
			t.Errorf("SecondsLeft(%d) = %d, want %d", c.unix, got, c.want)
		}
	}
}
