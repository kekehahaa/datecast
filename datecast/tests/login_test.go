
package tests

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kekehaha/urlshortener/internal/http-server/handlers/user/login"
	"kekehaha/urlshortener/internal/storage/gormsql"

	"golang.org/x/crypto/bcrypt"
)

type loginUser struct{ hash []byte }

func (u loginUser) GetUser(string) (*gormsql.User, error) {
	return &gormsql.User{HashedPassword: u.hash}, nil
}

func TestRejectedLogin(t *testing.T) {
	var data [32]byte
	if _, err := rand.Read(data[:]); err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword(data[:], bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	submitted := hex.EncodeToString(data[:])
	body, err := json.Marshal(login.Request{Username: "testuser", Password: submitted})
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	h := login.New(slog.New(slog.NewTextHandler(&logs, nil)), loginUser{hash}, nil, time.Minute, time.Hour, nil)
	for _, tc := range []struct {
		name string
		body []byte
		code int
	}{
		{"malformed JSON", []byte("{"), 400},
		{"missing fields", []byte("{}"), 422},
		{"incorrect password", body, 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h(w, httptest.NewRequest(http.MethodPost, "/user/login", bytes.NewReader(tc.body)))
			if w.Code != tc.code {
				t.Fatalf("expected %d, got %d", tc.code, w.Code)
			}
			if bytes.Contains(logs.Bytes(), []byte(submitted)) || bytes.Contains(w.Body.Bytes(), []byte(submitted)) {
				t.Fatal("password exposed in log or response")
			}
		})
	}
}
