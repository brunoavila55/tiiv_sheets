package main

import (
	"context"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/brunoavila55/tiiv_sheets/backend/internal/api"
	"github.com/brunoavila55/tiiv_sheets/backend/internal/auth"
	"github.com/brunoavila55/tiiv_sheets/backend/internal/store"
	"github.com/brunoavila55/tiiv_sheets/backend/web"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func must(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("variável de ambiente %s é obrigatória", k)
	}
	return v
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, must("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		loc = time.FixedZone("BRT", -3*3600)
	}

	secret := must("SESSION_SECRET")
	if len(secret) < 16 {
		log.Fatal("SESSION_SECRET precisa ter pelo menos 16 caracteres")
	}
	a := &api.API{
		Store: st,
		Auth:  auth.New(must("APP_PASSWORD"), secret, env("COOKIE_SECURE", "false") == "true"),
		Loc:   loc,
	}
	mux := http.NewServeMux()
	a.Routes(mux)
	mux.Handle("/", spa(web.Dist()))

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           security(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	log.Printf("TIIV Sheets ouvindo em %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		// CSRF simples: escrita na API só com mesmo Origin (quando o navegador informa)
		if r.Method != http.MethodGet && r.Method != http.MethodHead && strings.HasPrefix(r.URL.Path, "/api/") {
			if o := r.Header.Get("Origin"); o != "" && !strings.HasSuffix(o, "://"+r.Host) {
				http.Error(w, `{"error":"origem não permitida"}`, http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// spa serve o build do React; rotas desconhecidas caem no index.html.
func spa(dist fs.FS) http.Handler {
	files := http.FileServer(http.FS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(dist, p); err != nil {
			r.URL.Path = "/"
			p = "index.html"
		}
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
