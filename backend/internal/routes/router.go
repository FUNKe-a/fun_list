package routes

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/FUNKe-a/fun_list/internal/handlers"
)

func CreateMux(h *handlers.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("/api/", http.StripPrefix("/api", h.ParseToken(apiMux(h))))

	// Built Vue app (npm run build → frontend/dist). In development you use
	// the Vite dev server instead, which proxies /api here.
	mux.Handle("/", spaHandler("frontend/dist"))

	return mux
}

func apiMux(h *handlers.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	staff := h.ValidateRole("moderator", "admin")
	admin := h.ValidateRole("admin")

	// directors
	mux.HandleFunc("GET /directors", h.ListDirectors)
	mux.HandleFunc("GET /directors/{id}", h.GetDirector)
	mux.HandleFunc("POST /directors", staff(h.PostDirector))
	mux.HandleFunc("PUT /directors/{id}", staff(h.PutDirector))
	mux.HandleFunc("DELETE /directors/{id}", staff(h.DeleteDirector))
	mux.HandleFunc("GET /directors/{id}/media", h.ListDirectorMedia)

	// media
	mux.HandleFunc("GET /media", h.ListMedia)
	mux.HandleFunc("GET /media/{id}", h.GetMedia)
	mux.HandleFunc("POST /media", staff(h.PostMedia))
	mux.HandleFunc("PUT /media/{id}", staff(h.PutMedia))
	mux.HandleFunc("DELETE /media/{id}", staff(h.DeleteMedia))

	// comments live under the media they belong to.
	// (ownership is checked inside the handlers)
	mux.HandleFunc("GET /media/{mediaID}/comments", h.ListComments)
	mux.HandleFunc("POST /media/{mediaID}/comments", h.ValidateToken(h.PostComment))
	// "mine" is more specific than {commentID}, so it wins for that exact path
	mux.HandleFunc("GET /media/{mediaID}/comments/mine", h.ValidateToken(h.GetMyComment))
	mux.HandleFunc("GET /media/{mediaID}/comments/{commentID}", h.GetComment)
	mux.HandleFunc("PUT /media/{mediaID}/comments/{commentID}", h.ValidateToken(h.PutComment))
	mux.HandleFunc("DELETE /media/{mediaID}/comments/{commentID}", h.ValidateToken(h.DeleteComment))

	// users (admin panel)
	mux.HandleFunc("GET /users", admin(h.ListUsers))
	mux.HandleFunc("PUT /users/{id}/role", admin(h.PutUserRole))
	mux.HandleFunc("DELETE /users/{id}", admin(h.DeleteUser))

	// the logged-in user's own profile
	mux.HandleFunc("GET /me", h.ValidateToken(h.GetMe))
	mux.HandleFunc("GET /me/comments", h.ValidateToken(h.ListMyComments))
	mux.HandleFunc("PUT /me/password", h.ValidateToken(h.PutMyPassword))

	// auth
	mux.HandleFunc("POST /auth/login", h.HandleLogin)
	mux.HandleFunc("POST /auth/register", h.HandleRegister)
	mux.HandleFunc("POST /auth/logout", h.HandleLogout)
	mux.HandleFunc("POST /auth/refresh", h.HandleRefresh)
	mux.HandleFunc("GET /auth/me", h.ValidateToken(h.HandleMe))

	return mux
}

// spaHandler serves the built Vue files, and index.html for any other path,
// so vue-router URLs like /media/3 still work on reload.
func spaHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}
