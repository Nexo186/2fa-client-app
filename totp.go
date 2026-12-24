package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

// Period is the length of one TOTP time window in seconds.
const Period = 30

// normalizeSecret removes spaces, dashes and padding from a Base32 secret
// and makes the letters upper case.
func normalizeSecret(secret string) string {
	clean := strings.ToUpper(secret)
	clean = strings.NewReplacer(" ", "", "-", "", "=", "").Replace(clean)
	return clean
}

// GenerateCode makes the 6-digit TOTP code for a Base32 secret at a given time.
func GenerateCode(secret string, at time.Time) (string, error) {
	clean := normalizeSecret(secret)
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return "", err
	}

	// The code changes every 30 seconds. The counter is the number of
	// 30-second windows since 1 January 1970 (Unix time 0).
	counter := uint64(at.Unix() / Period)

	// The standard puts the counter in an 8-byte message, big-end first.
	message := make([]byte, 8)
	binary.BigEndian.PutUint64(message, counter)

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
	return Period - int(at.Unix()%Period)
}
