// Package auth holds the password hashes and the rules of the login of bookrr.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Iterations of PBKDF2-SHA256 for a new hash (OWASP, 2023). A hash keeps
// its own count, so it can change without invalidating the old ones; a
// variable only so that the tests of other packages can make it cheap.
var Iterations = 600_000

const (
	scheme  = "pbkdf2-sha256"
	saltLen = 16
	keyLen  = 32
)

// MinPassword is the shortest password accepted.
const MinPassword = 8

var (
	ErrShortPassword = fmt.Errorf("the password must be at least %d characters long", MinPassword)
	ErrBadUsername   = errors.New("the username can't be empty or have spaces at the ends, nor a colon")
	ErrBadHash       = errors.New("the password hash is not valid (make one with: bookrr user hash)")
)

// CheckUsername tells whether name can be a username: HTTP Basic puts it
// before a colon, so it can't have one.
func CheckUsername(name string) error {
	if name == "" || strings.TrimSpace(name) != name || strings.Contains(name, ":") || !utf8.ValidString(name) || len(name) > 64 {
		return ErrBadUsername
	}
	return nil
}

// CheckPassword tells whether password is long enough.
func CheckPassword(password string) error {
	if utf8.RuneCountInString(password) < MinPassword {
		return ErrShortPassword
	}
	return nil
}

// Hash returns the hash of password to store:
// pbkdf2-sha256$<iterations>$<salt>$<key>, base64 without padding.
func Hash(password string) (string, error) {
	salt := make([]byte, saltLen)
	rand.Read(salt)
	return hash(password, salt, Iterations)
}

func hash(password string, salt []byte, iter int) (string, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iter, keyLen)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding
	return fmt.Sprintf("%s$%d$%s$%s", scheme, iter, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// parse splits a hash made by Hash.
func parse(encoded string) (iter int, salt, key []byte, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != scheme {
		return 0, nil, nil, ErrBadHash
	}
	iter, err = strconv.Atoi(parts[1])
	if err != nil || iter < 1 || iter > 100_000_000 {
		return 0, nil, nil, ErrBadHash
	}
	enc := base64.RawStdEncoding
	if salt, err = enc.DecodeString(parts[2]); err != nil || len(salt) < 8 {
		return 0, nil, nil, ErrBadHash
	}
	if key, err = enc.DecodeString(parts[3]); err != nil || len(key) < 16 {
		return 0, nil, nil, ErrBadHash
	}
	return iter, salt, key, nil
}

// ValidHash tells whether encoded is a hash Verify can check.
func ValidHash(encoded string) error {
	_, _, _, err := parse(encoded)
	return err
}

// Verify tells whether password is the one of encoded.
func Verify(password, encoded string) bool {
	iter, salt, key, err := parse(encoded)
	if err != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(key))
	return err == nil && subtle.ConstantTimeCompare(got, key) == 1
}

// Derive returns the PBKDF2 key of password with salt, hex-encoded: a
// fingerprint of a password that can be kept without the password itself.
func Derive(password string, salt []byte) string {
	key, _ := pbkdf2.Key(sha256.New, password, salt, Iterations, keyLen)
	return fmt.Sprintf("%x", key)
}
