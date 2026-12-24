package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Period is the length of one TOTP time window in seconds.
const Period = 30

// minSecretBytes is the shortest accepted decoded secret (80 bits,
// i.e. 16 Base32 characters, as commonly issued by authenticators).
const minSecretBytes = 10

var (
	errInvalidSecret = errors.New("secret key is not valid Base32")
	errShortSecret   = errors.New("secret key is too short: it must be at least 16 characters")
)

// normalizeSecret removes whitespace, dashes and padding from a Base32
// secret and makes the letters upper case.
func normalizeSecret(secret string) string {
	var b strings.Builder
	b.Grow(len(secret))
	for _, r := range secret {
		if unicode.IsSpace(r) || r == '-' || r == '=' {
			continue
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

// decodeSecret turns a Base32 secret into its raw key bytes, rejecting
// empty, malformed and trivially short secrets.
func decodeSecret(secret string) ([]byte, error) {
	clean := normalizeSecret(secret)
	if clean == "" {
		return nil, errInvalidSecret
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return nil, errInvalidSecret
	}
	if len(key) < minSecretBytes {
		return nil, errShortSecret
	}
	return key, nil
}

// GenerateCode makes the 6-digit TOTP code for a Base32 secret at a given time.
func GenerateCode(secret string, at time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}

	// The code changes every 30 seconds. The counter is the number of
	// 30-second windows since 1 January 1970 (Unix time 0). Go integer
	// division truncates toward zero, so adjust to a floor division to
	// keep pre-epoch times in the right window.
	counter := at.Unix() / Period
	if at.Unix()%Period < 0 {
		counter--
	}

	// The standard puts the counter in an 8-byte message, big-end first.
	message := make([]byte, 8)
	binary.BigEndian.PutUint64(message, uint64(counter))

	// Make a keyed hash (HMAC-SHA1) of the message with the secret key.
	mac := hmac.New(sha1.New, key)
	mac.Write(message)
	sum := mac.Sum(nil)

	// Dynamic truncation: take 4 bytes, drop the sign bit, take 6 digits.
	offset := sum[len(sum)-1] & 0x0f
	number := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	return fmt.Sprintf("%06d", number%1000000), nil
}

// SecondsLeft is the number of seconds until the current code changes.
func SecondsLeft(at time.Time) int {
	// Modulo that stays positive for pre-epoch times too.
	r := ((at.Unix() % Period) + Period) % Period
	return int(Period - r)
}
