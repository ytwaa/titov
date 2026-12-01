package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"expense-tracker/internal/repository"
)

const (
	SessionCookie   = "session_id"
	SessionLifetime = 7 * 24 * time.Hour
)

type userIDKey struct{}

func NewSessionID() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok && id > 0
}

func SetSessionCookie(w http.ResponseWriter, secret, id string, expires time.Time) {
	http.SetCookie(w, sessionCookie(signSession(secret, id), expires, int(time.Until(expires).Seconds())))
}

func SessionIDFromCookie(r *http.Request, secret string) (string, bool) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil || cookie.Value == "" {
		return "", false
	}
	return openSession(secret, cookie.Value)
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, sessionCookie("", time.Unix(0, 0), -1))
}

func sessionCookie(value string, expires time.Time, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     SessionCookie,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
		MaxAge:   maxAge,
	}
}

func LoadUser(secret string, sessions repository.SessionRepository, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := SessionIDFromCookie(r, secret)
		if !ok {
			if _, err := r.Cookie(SessionCookie); err == nil {
				ClearSessionCookie(w)
			}
			next.ServeHTTP(w, r)
			return
		}
		session, err := sessions.GetSession(id)
		if err != nil {
			if !errors.Is(err, repository.ErrNotFound) {
				log.Printf("сессия: %v", err)
			}
			ClearSessionCookie(w)
			next.ServeHTTP(w, r)
			return
		}
		if time.Now().After(session.ExpiresAt) {
			if err := sessions.DeleteSession(session.ID); err != nil {
				log.Printf("удаление просроченной сессии: %v", err)
			}
			ClearSessionCookie(w)
			next.ServeHTTP(w, r)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey{}, session.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func signSession(secret, id string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id))
	return id + "." + hex.EncodeToString(mac.Sum(nil))
}

func openSession(secret, value string) (string, bool) {
	id, sig, ok := strings.Cut(value, ".")
	if !ok || id == "" || sig == "" {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id))
	got, err := hex.DecodeString(sig)
	if err != nil || !hmac.Equal(mac.Sum(nil), got) {
		return "", false
	}
	return id, true
}

func Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserID(r.Context()); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}
