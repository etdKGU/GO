package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

var SessionSecret string

func signSession(id string) string {
	mac := hmac.New(sha256.New, []byte(SessionSecret))
	mac.Write([]byte(id))
	return id + "." + hex.EncodeToString(mac.Sum(nil))
}

func verifySession(value string) (string, bool) {
	id, _, found := strings.Cut(value, ".")
	if !found {
		return "", false
	}
	if !hmac.Equal([]byte(signSession(id)), []byte(value)) {
		return "", false
	}
	return id, true
}
