package auth_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"timterests/internal/auth"
)

func newRequest() *http.Request {
	return httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
}

func TestNewAuth(t *testing.T) {
	t.Parallel()

	a := auth.NewAuth("test-session", testSessionKey)
	if a == nil {
		t.Fatal("expected non-nil Auth")
	}
}

func TestIsAuthenticated(t *testing.T) {
	t.Parallel()

	t.Run("unauthenticated request returns false", func(t *testing.T) {
		t.Parallel()

		a := auth.NewAuth("test-session", testSessionKey)
		r := newRequest()

		if a.IsAuthenticated(r) {
			t.Error("expected unauthenticated for fresh request")
		}
	})

	t.Run("authenticated after setting session", func(t *testing.T) {
		t.Parallel()

		a := auth.NewAuth("test-session", testSessionKey)
		r := newRequest()
		w := httptest.NewRecorder()

		err := a.SetSessionValue(w, r, map[any]any{"email": "user@example.com"})
		if err != nil {
			t.Fatalf("SetSessionValue failed: %v", err)
		}

		// Use a fresh request with the saved cookie to avoid gorilla's request-level cache,
		// which would make the assertion pass even if session.Save were never called.
		r2 := newRequest()
		for _, c := range w.Result().Cookies() {
			r2.AddCookie(c)
		}

		if !a.IsAuthenticated(r2) {
			t.Error("expected authenticated after setting email session value")
		}
	})

	t.Run("not authenticated with non-email session key", func(t *testing.T) {
		t.Parallel()

		a := auth.NewAuth("test-session", testSessionKey)
		r := newRequest()
		w := httptest.NewRecorder()

		err := a.SetSessionValue(w, r, map[any]any{"role": "admin"})
		if err != nil {
			t.Fatalf("SetSessionValue failed: %v", err)
		}

		if a.IsAuthenticated(r) {
			t.Error("expected unauthenticated when only non-email key is set")
		}
	})
}

func TestSetSessionValue(t *testing.T) {
	t.Parallel()

	t.Run("authenticates user when multiple session values are set", func(t *testing.T) {
		t.Parallel()

		a := auth.NewAuth("test-session", testSessionKey)
		r := newRequest()
		w := httptest.NewRecorder()

		values := map[any]any{
			"email": "test@example.com",
			"role":  "admin",
		}

		err := a.SetSessionValue(w, r, values)
		if err != nil {
			t.Fatalf("SetSessionValue failed: %v", err)
		}

		r2 := newRequest()
		for _, c := range w.Result().Cookies() {
			r2.AddCookie(c)
		}

		if !a.IsAuthenticated(r2) {
			t.Error("expected authenticated after setting email")
		}
	})

	t.Run("non-string session value yields unauthenticated", func(t *testing.T) {
		t.Parallel()

		a := auth.NewAuth("test-session", testSessionKey)
		r := newRequest()
		w := httptest.NewRecorder()

		err := a.SetSessionValue(w, r, map[any]any{"email": 12345})
		if err != nil {
			t.Fatalf("SetSessionValue failed: %v", err)
		}

		r2 := newRequest()
		for _, c := range w.Result().Cookies() {
			r2.AddCookie(c)
		}

		if a.IsAuthenticated(r2) {
			t.Error("expected unauthenticated when email is non-string type")
		}
	})
}

func TestSignedInMarker(t *testing.T) {
	t.Parallel()

	a := auth.NewAuth("test-session", testSessionKey)

	marker := func(rec *httptest.ResponseRecorder) *http.Cookie {
		for _, cookie := range rec.Result().Cookies() {
			if cookie.Name == "signed_in" {
				return cookie
			}
		}

		t.Fatal("expected a signed_in cookie")

		return nil
	}

	rec := httptest.NewRecorder()

	err := a.SetSessionValue(rec, newRequest(), map[any]any{"email": "user@example.com"})
	if err != nil {
		t.Fatalf("SetSessionValue failed: %v", err)
	}

	cookie := marker(rec)
	if cookie.HttpOnly || cookie.MaxAge <= 0 {
		t.Errorf("signing in should set a marker scripts can read, got %+v", cookie)
	}

	req := newRequest()
	req.AddCookie(cookie)

	if a.IsAuthenticated(req) {
		t.Error("the marker alone must not sign anyone in")
	}

	rec = httptest.NewRecorder()

	err = a.ClearSession(rec, newRequest())
	if err != nil {
		t.Fatalf("ClearSession failed: %v", err)
	}

	if cookie := marker(rec); cookie.MaxAge >= 0 {
		t.Errorf("signing out should expire the marker, got MaxAge %d", cookie.MaxAge)
	}
}

// signedCookie returns a session cookie for a signed-in admin, issued the given time ago and signed with key.
func signedCookie(t *testing.T, key string, age time.Duration) *http.Cookie {
	t.Helper()

	rec := httptest.NewRecorder()

	err := auth.NewAuth("test-session", key).SetSessionValue(rec, newRequest(), map[any]any{"email": "user@example.com"})
	if err != nil {
		t.Fatalf("SetSessionValue failed: %v", err)
	}

	cookie := rec.Result().Cookies()[0]

	decoded, err := base64.URLEncoding.DecodeString(cookie.Value)
	if err != nil {
		t.Fatalf("failed to decode the session cookie: %v", err)
	}

	payload := fmt.Sprintf("%d|%s", time.Now().Add(-age).Unix(), strings.SplitN(string(decoded), "|", 3)[1])
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(cookie.Name + "|" + payload))

	cookie.Value = base64.URLEncoding.EncodeToString(append([]byte(payload+"|"), mac.Sum(nil)...))

	return cookie
}

func TestSessionCookieIsAcceptedOnlyWhenSignedAndRecent(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		cookie *http.Cookie
		want   bool
	}{
		"signed 23 hours ago":       {signedCookie(t, testSessionKey, 23*time.Hour), true},
		"signed 25 hours ago":       {signedCookie(t, testSessionKey, 25*time.Hour), false},
		"signed with another key":   {signedCookie(t, strings.Repeat("x", auth.MinSessionKeyLength), 0), false},
		"made up without signature": {&http.Cookie{Name: "test-session", Value: "email=user@example.com"}, false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := newRequest()
			r.AddCookie(tt.cookie)

			if got := auth.NewAuth("test-session", testSessionKey).IsAuthenticated(r); got != tt.want {
				t.Errorf("signed in = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSigningInTurnsOffVisitorView(t *testing.T) {
	t.Parallel()

	a := auth.NewAuth("test-session", testSessionKey)
	rec := httptest.NewRecorder()

	err := a.SetSessionValue(rec, newRequest(), map[any]any{"email": "user@example.com"})
	if err != nil {
		t.Fatalf("SetSessionValue failed: %v", err)
	}

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "view_as_visitor" && cookie.MaxAge < 0 {
			return
		}
	}

	t.Error("signing in should clear the view_as_visitor cookie")
}
