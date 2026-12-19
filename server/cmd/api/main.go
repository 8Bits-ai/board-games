// Command api is the composition root: it picks adapters from environment
// variables and wires them into the application services.
//
//	PORT              listen port (default 8080)
//	AUTH_MODE         firebase | dev            (default firebase)
//	USER_STORE        firestore | memory        (default firestore)
//	GCP_PROJECT       GCP / Firebase project id (required for firebase/firestore)
//	STATIC_DIR        built web app to serve (optional)
//	FIREBASE_AUTH_HOST proxy target for /__/auth (default <GCP_PROJECT>.firebaseapp.com)
//	ALLOWED_ORIGINS   comma-separated websocket origin patterns, e.g. "oyun.example.com,localhost:*"
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"partygames/gamekit"
	_ "partygames/games/all"
	"partygames/internal/adapters/in/httpapi"
	"partygames/internal/adapters/in/ws"
	"partygames/internal/adapters/out/content"
	"partygames/internal/adapters/out/devauth"
	"partygames/internal/adapters/out/firebaseauth"
	"partygames/internal/adapters/out/firestore"
	"partygames/internal/adapters/out/memory"
	"partygames/internal/adapters/out/sysclock"
	"partygames/internal/app"
	"partygames/internal/ports"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	project := os.Getenv("GCP_PROJECT")

	// --- auth adapter ---
	var auth ports.AuthVerifier
	switch mode := env("AUTH_MODE", "firebase"); mode {
	case "dev":
		log.Warn("AUTH_MODE=dev: anyone can log in, never use in production")
		auth = devauth.Verifier{}
	case "firebase":
		v, err := firebaseauth.New(ctx, project)
		if err != nil {
			return err
		}
		auth = v
	default:
		return errors.New("unknown AUTH_MODE " + mode)
	}

	// --- user store adapter ---
	var users ports.UserRepo
	var idents ports.IdentityRepo
	switch store := env("USER_STORE", "firestore"); store {
	case "memory":
		m := memory.NewUsers()
		users, idents = m, m
	case "firestore":
		f, err := firestore.New(ctx, project)
		if err != nil {
			return err
		}
		defer f.Close()
		users, idents = f, f
	default:
		return errors.New("unknown USER_STORE " + store)
	}

	// --- realtime adapters (single instance; swap for Redis to scale out) ---
	clock := sysclock.Clock{}
	roomStore := memory.NewRoomStore()
	bus := memory.NewBus()
	var rooms *app.RoomService
	sched := memory.NewScheduler(func(code string) { rooms.Tick(context.Background(), code) })
	rooms = app.NewRoomService(roomStore, bus, sched, clock, content.Embedded{}, gamekit.Default, log)
	userSvc := app.NewUserService(users, idents, auth, clock)

	mux := http.NewServeMux()
	// Firebase Auth helper pages on our own origin (see FirebaseAuthProxy).
	if host := env("FIREBASE_AUTH_HOST", firebaseHost()); host != "" {
		mux.Handle("/__/", httpapi.FirebaseAuthProxy(host))
	}
	httpapi.New(userSvc, gamekit.Default.List, os.Getenv("STATIC_DIR"), log).Register(mux)
	var origins []string
	if o := os.Getenv("ALLOWED_ORIGINS"); o != "" {
		origins = strings.Split(o, ",")
	}
	mux.Handle("GET /ws", ws.NewGateway(userSvc, rooms, bus, origins, log))

	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				rooms.Cleanup(ctx)
			}
		}
	}()

	srv := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("listening", "addr", srv.Addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// firebaseHost is <project>.firebaseapp.com when running with Firebase auth.
func firebaseHost() string {
	if env("AUTH_MODE", "firebase") != "firebase" || os.Getenv("GCP_PROJECT") == "" {
		return ""
	}
	return os.Getenv("GCP_PROJECT") + ".firebaseapp.com"
}
