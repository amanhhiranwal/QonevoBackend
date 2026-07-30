package middleware

import (
	"context"
	"net/http"

	"qonevo-backend/internal/utils"
)

func RequireAuth(next http.Handler) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		cookie, err := r.Cookie("token")

		if err != nil || cookie.Value == "" {

			http.Redirect(
				w,
				r,
				"/login",
				http.StatusSeeOther,
			)

			return
		}

		claims, err := utils.ValidateToken(cookie.Value)

		if err != nil {

			http.SetCookie(w, &http.Cookie{
				Name:   "token",
				Value:  "",
				Path:   "/",
				MaxAge: -1,
			})

			http.Redirect(
				w,
				r,
				"/login",
				http.StatusSeeOther,
			)

			return
		}

		ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}


func RedirectIfAuthenticated(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		cookie, err := r.Cookie("token")

		if err == nil && cookie.Value != "" {

			_, err := utils.ValidateToken(cookie.Value)

			if err == nil {

				http.Redirect(
					w,
					r,
					"/dashboard",
					http.StatusSeeOther,
				)

				return
			}
		}

		next.ServeHTTP(w, r)
	})
}