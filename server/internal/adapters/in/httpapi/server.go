// Package httpapi exposes the REST API (profile, games list) and serves the
// built web app.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"partygames/gamekit"
	"partygames/internal/app"
	"partygames/internal/domain"
)

type Server struct {
	users     *app.UserService
	games     func() []gamekit.Meta
	staticDir string
	log       *slog.Logger
}

func New(users *app.UserService, games func() []gamekit.Meta, staticDir string, log *slog.Logger) *Server {
	return &Server{users: users, games: games, staticDir: staticDir, log: log}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/games", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, s.games()) })
	mux.HandleFunc("GET /api/consent", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]string{"version": app.ConsentVersion})
	})
	mux.HandleFunc("GET /api/me", s.auth(true, s.getMe))
	mux.HandleFunc("POST /api/me", s.auth(false, s.register))
	mux.HandleFunc("PATCH /api/me", s.auth(true, s.rename))
	mux.HandleFunc("DELETE /api/me", s.auth(true, s.deleteMe))
	mux.HandleFunc("GET /api/me/export", s.auth(true, s.export))
	if s.staticDir != "" {
		mux.Handle("/", spa(s.staticDir))
	}
}

type authed func(w http.ResponseWriter, r *http.Request, id domain.Identity, u *domain.User)

func (s *Server) auth(requireProfile bool, h authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeErr(w, domain.ErrUnauthenticated)
			return
		}
		id, u, err := s.users.Authenticate(r.Context(), token)
		if err != nil {
			s.fail(w, err)
			return
		}
		if requireProfile && u == nil {
			writeErr(w, app.ErrProfileRequired)
			return
		}
		h(w, r, id, u)
	}
}

func (s *Server) getMe(w http.ResponseWriter, _ *http.Request, _ domain.Identity, u *domain.User) {
	writeJSON(w, 200, u)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request, id domain.Identity, _ *domain.User) {
	var body struct {
		DisplayName string `json:"displayName"`
		Consent     string `json:"consent"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeErr(w, domain.Errf("BAD_REQUEST", "Geçersiz istek"))
		return
	}
	u, err := s.users.Register(r.Context(), id, body.DisplayName, body.Consent)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 201, u)
}

func (s *Server) rename(w http.ResponseWriter, r *http.Request, _ domain.Identity, u *domain.User) {
	var body struct {
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeErr(w, domain.Errf("BAD_REQUEST", "Geçersiz istek"))
		return
	}
	nu, err := s.users.Rename(r.Context(), *u, body.DisplayName)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, nu)
}

func (s *Server) deleteMe(w http.ResponseWriter, r *http.Request, id domain.Identity, u *domain.User) {
	if err := s.users.Delete(r.Context(), id, *u); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) export(w http.ResponseWriter, r *http.Request, id domain.Identity, u *domain.User) {
	w.Header().Set("Content-Disposition", `attachment; filename="verilerim.json"`)
	writeJSON(w, 200, s.users.Export(r.Context(), id, *u))
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	var de *domain.Error
	if !errors.As(err, &de) && !errors.Is(err, domain.ErrUnauthenticated) {
		s.log.Error("request failed", "err", err)
	}
	writeErr(w, err)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	var de *domain.Error
	switch {
	case errors.Is(err, domain.ErrUnauthenticated):
		writeJSON(w, 401, domain.Errf("UNAUTHENTICATED", "Oturum geçersiz, tekrar giriş yap"))
	case errors.As(err, &de):
		code := 400
		if de.Code == app.ErrProfileRequired.Code {
			code = 404
		}
		writeJSON(w, code, de)
	default:
		writeJSON(w, 500, domain.Errf("INTERNAL", "Beklenmeyen bir hata oluştu"))
	}
}

// spa serves static files and falls back to index.html for client routes.
func spa(dir string) http.Handler {
	fsrv := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		fsrv.ServeHTTP(w, r)
	})
}
