package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type serviceConfig struct {
	Domain   string
	Address  string
	Database string
	TLSCert  string
	TLSKey   string
}

type candidate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type election struct {
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Status     string      `json:"status"`
	OpensAt    time.Time   `json:"opensAt"`
	ClosesAt   time.Time   `json:"closesAt"`
	Candidates []candidate `json:"candidates"`
}

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	if len(os.Args) != 3 || os.Args[1] != "serve" {
		log.Fatal("usage: securevote serve <configuration.json>")
	}
	serve(os.Args[2])
}

func serve(configFile string) {
	config := readConfig(configFile)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	startup, release := context.WithTimeout(ctx, 8*time.Second)
	poolConfig, err := pgxpool.ParseConfig(config.Database)
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	poolConfig.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(startup, poolConfig)
	if err != nil {
		log.Fatal("could not create database pool")
	}
	defer pool.Close()
	err = pool.Ping(startup)
	release()
	if err != nil {
		log.Fatal("database connection unavailable")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "service": config.Domain})
	})
	mux.HandleFunc("GET /public/elections/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		item := election{ID: r.PathValue("id")}
		var candidates []byte
		err := pool.QueryRow(ctx, "SELECT title, status, opens_at, closes_at, candidates FROM public.elections WHERE id = $1", item.ID).
			Scan(&item.Title, &item.Status, &item.OpensAt, &item.ClosesAt, &candidates)
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"status": "not_found"})
			return
		}
		if err != nil || json.Unmarshal(candidates, &item.Candidates) != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, item)
	})

	handler := http.Handler(mux)
	if config.Domain == "ballot" {
		handler = ballotHeaders(handler)
	}
	server := &http.Server{
		Addr: config.Address, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 8 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second,
		MaxHeaderBytes: 16 << 10, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		ErrorLog: log.New(io.Discard, "", 0),
	}
	go func() {
		<-ctx.Done()
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(stop)
	}()
	log.Printf("%s HTTPS listener starting", config.Domain)
	if err := server.ListenAndServeTLS(config.TLSCert, config.TLSKey); err != nil && err != http.ErrServerClosed {
		log.Fatal("HTTPS listener failed")
	}
}

func readConfig(path string) serviceConfig {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal("could not open service configuration")
	}
	defer file.Close()
	var config serviceConfig
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if decoder.Decode(&config) != nil ||
		(config.Domain != "issuer" && config.Domain != "ballot") ||
		(config.Domain == "issuer" && config.Address != "127.0.0.1:8443") ||
		(config.Domain == "ballot" && config.Address != "127.0.0.1:9443") ||
		config.Database == "" || config.TLSCert == "" || config.TLSKey == "" {
		log.Fatal("invalid local service configuration")
	}
	return config
}

func ballotHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name := range r.Header {
			switch http.CanonicalHeaderKey(name) {
			case "Accept", "Accept-Encoding", "Content-Type", "Content-Length", "User-Agent", "Connection":
			default:
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "header_not_allowed"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
