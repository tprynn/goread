package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/mjibson/goon"
	"google.golang.org/appengine/user"
)

type contextKey int

const sessionUserKey contextKey = 0

type SessionUser struct {
	ID    string
	Email string
	Admin bool
}

const sessionCookieName = "goread-session"
const sessionDuration = 365 * 24 * time.Hour

func currentUser(c context.Context) *SessionUser {
	if u, ok := c.Value(sessionUserKey).(*SessionUser); ok {
		return u
	}
	return nil
}

func isAdmin(c context.Context) bool {
	u := currentUser(c)
	return u != nil && u.Admin
}

func generateSessionToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// injectSession populates the context with a SessionUser by checking
// the App Engine user service first, then falling back to the custom
// long-lived session cookie.
func injectSession(c context.Context, r *http.Request) (context.Context, *SessionUser) {
	if cu := user.Current(c); cu != nil {
		su := &SessionUser{ID: cu.ID, Email: cu.Email, Admin: cu.Admin}
		return context.WithValue(c, sessionUserKey, su), su
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return c, nil
	}
	gn := goon.FromContext(c)
	sess := &Session{Id: cookie.Value}
	if err := gn.Get(sess); err != nil || sess.Expires.Before(time.Now()) {
		return c, nil
	}
	su := &SessionUser{ID: sess.UserID, Email: sess.Email, Admin: sess.Admin}
	return context.WithValue(c, sessionUserKey, su), su
}
