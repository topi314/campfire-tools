package xrand

import (
	"crypto/rand"
	"math/big"
)

// SecureCode is like Code, from crypto/rand: for values others mustn't guess, like the token and the secret of the
// links of hand-out sessions.
func SecureCode(length int) string {
	max := big.NewInt(int64(len(letters)))
	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			// crypto/rand doesn't fail on the systems Go supports.
			panic(err)
		}
		b[i] = letters[n.Int64()]
	}
	return string(b)
}
