package auth

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// iterations follows OWASP's PBKDF2-HMAC-SHA256 recommendation. Checking a
// password takes a noticeable fraction of a second, which also slows guessing.
const iterations = 600_000

var b64 = base64.RawStdEncoding

// HashPassword returns a salted hash of password in the form
// "pbkdf2-sha256$<iterations>$<salt>$<key>".
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iterations, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// CheckPassword reports whether password matches hash. A malformed hash
// matches nothing.
func CheckPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false
	}
	salt, err1 := b64.DecodeString(parts[2])
	want, err2 := b64.DecodeString(parts[3])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
	return err == nil && hmac.Equal(got, want)
}

// SessionToken derives the session cookie value from a password hash. It is
// stateless, so sessions survive restarts, and changing the password
// invalidates every existing session.
func SessionToken(hash string) string {
	mac := hmac.New(sha256.New, []byte(hash))
	mac.Write([]byte("mac-monitor session"))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
