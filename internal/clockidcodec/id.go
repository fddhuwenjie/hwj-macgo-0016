package clockidcodec

import (
	"crypto/rand"
	"encoding/hex"
	"sync/atomic"
)

var seq uint64

// NewID generates a unique identifier with a prefix.
func NewID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	suffix := atomic.AddUint64(&seq, 1)
	return prefix + "-" + hex.EncodeToString(b) + "-" + itoa(suffix)
}

func itoa(v uint64) string {
	const digits = "0123456789"
	buf := make([]byte, 20)
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = digits[v%10]
		v /= 10
	}
	return string(buf[i:])
}
