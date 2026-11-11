package events

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
)

var slugEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// RandomSlug returns 10 random lowercase base32 characters ([a-z2-7]).
func RandomSlug() string {
	b := make([]byte, 6) // 48 bits -> 10 chars after trimming
	_, _ = rand.Read(b)
	return strings.ToLower(slugEncoding.EncodeToString(b))[:10]
}
