package auth

import (
	"fmt"
	"maps"
	"net/http"

	"github.com/gorilla/sessions"
)

// SessionStore wraps sessions.CookieStore to allow custom methods.
type SessionStore struct {
	*sessions.CookieStore

	sessionName string
}

// MinSessionKeyLength is the shortest accepted signing key. Anything weaker and
// a forged cookie becomes a realistic route straight past authentication.
const MinSessionKeyLength = 32

// sessionMaxAge is how long a sign-in lasts, in seconds.
const sessionMaxAge = 24 * 60 * 60

// InitializeSession initializes the session store with options.
//
// name identifies the cookie and is public. key signs it and is a secret — they
// are deliberately separate, because a value that appears in a cookie name can
// never be trusted to protect its contents.
func InitializeSession(name, key string) *SessionStore {
	store := sessions.NewCookieStore([]byte(key))
	store.Options = &sessions.Options{
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		// Lax, not Strict: Strict withholds the cookie on the redirect back from
		// Cognito, so the first request after signing in bounces to /login.
		SameSite: http.SameSiteLaxMode,
	}
	// Sets both when the browser drops the cookie and when the server stops accepting it.
	store.MaxAge(sessionMaxAge)

	sess := &SessionStore{
		store,
		name,
	}

	return sess
}

// SetSessionValue sets a map of key-value pairs to a global session.
func (store *SessionStore) SetSessionValue(w http.ResponseWriter, r *http.Request, values map[any]any) error {
	session, err := store.Get(r, store.sessionName)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	maps.Copy(session.Values, values)

	err = session.Save(r, w)
	if err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	setSignedInMarker(w, session.Options.MaxAge)
	clearVisitorView(w)

	return nil
}

// visitorViewCookie is set by the header's View as visitor switch. Anyone can set it, but it only takes access away.
const visitorViewCookie = "view_as_visitor"

// viewsAsVisitor reports whether the View as visitor switch is on.
func viewsAsVisitor(r *http.Request) bool {
	cookie, err := r.Cookie(visitorViewCookie)

	return err == nil && cookie.Value == "true"
}

// clearVisitorView turns the View as visitor switch off, so signing in always leads to the admin pages.
func clearVisitorView(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     visitorViewCookie,
		Path:     "/",
		MaxAge:   -1,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// setSignedInMarker sets a cookie that scripts can read, so cached public pages know to show the Edit
// button. It proves nothing: every admin route still checks the signed session.
func setSignedInMarker(w http.ResponseWriter, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     "signed_in",
		Value:    "true",
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSession drops every value and expires the cookie.
func (store *SessionStore) ClearSession(w http.ResponseWriter, r *http.Request) error {
	session, err := store.Get(r, store.sessionName)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	clear(session.Values)

	session.Options.MaxAge = -1

	err = session.Save(r, w)
	if err != nil {
		return fmt.Errorf("failed to clear session: %w", err)
	}

	setSignedInMarker(w, session.Options.MaxAge)
	clearVisitorView(w)

	return nil
}

// GetSessionValue retrieves a value from the session using the provided key.
func (store *SessionStore) GetSessionValue(r *http.Request, key any) string {
	session, err := store.Get(r, store.sessionName)
	if err != nil {
		return ""
	}

	value := session.Values[key]
	if value == nil {
		return ""
	}

	str, ok := value.(string)
	if !ok {
		return ""
	}

	return str
}
