package middleware

import (
	"context"
	"net/http"

	"github.com/gorilla/sessions"
)

var Store *sessions.CookieStore

func init() {
	Store = sessions.NewCookieStore([]byte("bkash-super-secret-key-2024"))
	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
	}
}

type contextKey string
const UserIDKey contextKey = "userID"

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, _ := Store.Get(r, "bkash-session")
		uid, ok := sess.Values["user_id"]
		if !ok || uid == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), UserIDKey, uid.(int64))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserID(r *http.Request) int64 {
	uid, _ := r.Context().Value(UserIDKey).(int64)
	return uid
}

func SetSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	sess, _ := Store.Get(r, "bkash-session")
	sess.Values["user_id"] = userID
	return sess.Save(r, w)
}

func ClearSession(w http.ResponseWriter, r *http.Request) {
	sess, _ := Store.Get(r, "bkash-session")
	sess.Options.MaxAge = -1
	sess.Save(r, w)
}
