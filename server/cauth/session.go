package cauth

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/http"

	"github.com/topi314/campfire-tools/server/database"
)

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")

type sessionKey struct{}

var sessionContextKey = &sessionKey{}

func SetSession(ctx context.Context, session database.SessionWithUser) context.Context {
	return context.WithValue(ctx, sessionContextKey, session)
}

func GetSession(r *http.Request) database.SessionWithUser {
	return r.Context().Value(sessionContextKey).(database.SessionWithUser)
}

// RandomStr returns a random string for session IDs and OAuth states, so it has to come from a secure source.
func RandomStr(length int) string {
	b := make([]rune, length)
	limit := big.NewInt(int64(len(letters)))
	for i := range b {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			panic(err)
		}
		b[i] = letters[n.Int64()]
	}
	return string(b)
}
