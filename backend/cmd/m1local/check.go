package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func checkDB(root string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	for _, d := range domains {
		data, err := os.ReadFile(filepath.Join(root, d.name+".json"))
		if err != nil {
			return err
		}
		var cfg config
		if err := json.Unmarshal(data, &cfg); err != nil {
			return err
		}
		c, err := pgx.ParseConfig(cfg.Database)
		if err != nil {
			return errors.New("service database configuration invalid")
		}
		if err := checkOwnDatabase(ctx, d, c); err != nil {
			return err
		}
	}

	roots, err := readCA(root)
	if err != nil {
		return err
	}
	return checkHTTPS(roots)
}

func readCA(root string) (*x509.CertPool, error) {
	ca, err := os.ReadFile(filepath.Join(root, "ca.pem"))
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return nil, errors.New("test CA could not be loaded")
	}
	return roots, nil
}

func httpsClient(roots *x509.CertPool) *http.Client {
	return &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots},
		},
	}
}

func waitReady(root string) error {
	roots, err := readCA(root)
	if err != nil {
		return err
	}
	client := httpsClient(roots)
	defer client.CloseIdleConnections()
	for _, domain := range domains {
		url := "https://127.0.0.1:" + domain.port + "/healthz"
		deadline := time.Now().Add(12 * time.Second)
		for {
			body, err := get(client, url, "", http.StatusOK)
			var status map[string]string
			if err == nil && json.Unmarshal(body, &status) == nil &&
				status["status"] == "ready" && status["service"] == domain.name {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("HTTPS service %s did not become ready", domain.name)
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	return nil
}

func checkOwnDatabase(ctx context.Context, d domain, c *pgx.ConnConfig) error {
	conn, err := pgx.ConnectConfig(ctx, c)
	if err != nil {
		return fmt.Errorf("%s could not connect to own DB", d.name)
	}
	defer conn.Close(ctx)
	var id string
	if err := conn.QueryRow(ctx, "SELECT id FROM public.elections WHERE id=$1", "demo-2026").Scan(&id); err != nil || id != "demo-2026" {
		return fmt.Errorf("%s could not read demo election", d.name)
	}
	// Selecting no rows makes this probe harmless even if a role is overprivileged.
	_, err = conn.Exec(ctx, "UPDATE public.elections SET title=title WHERE false")
	if !denied(err) {
		return fmt.Errorf("%s write was not denied", d.name)
	}
	for _, other := range domains {
		if other == d {
			continue
		}
		foreign := c.Copy()
		foreign.Database = other.database()
		outside, err := pgx.ConnectConfig(ctx, foreign)
		if outside != nil {
			outside.Close(ctx)
		}
		if !denied(err) {
			return fmt.Errorf("%s connection to %s was not denied", d.name, other.database())
		}
	}
	fmt.Println("DB PASS:", d.name, "read its election; write and cross-DB connection denied")
	return nil
}

func denied(err error) bool {
	var denied *pgconn.PgError
	return errors.As(err, &denied) && denied.Code == "42501"
}

func checkHTTPS(roots *x509.CertPool) error {
	const endpoint = "/public/elections/demo-2026"
	client := httpsClient(roots)
	defer client.CloseIdleConnections()
	issuer, err := get(client, "https://127.0.0.1:8443"+endpoint, "", http.StatusOK)
	if err != nil {
		return err
	}
	ballotURL := "https://127.0.0.1:9443" + endpoint
	ballot, err := get(client, ballotURL, "", http.StatusOK)
	if err != nil {
		return err
	}
	if !bytes.Equal(issuer, ballot) {
		return errors.New("public election differs between services")
	}
	for _, header := range []string{"Authorization", "Cookie", "Traceparent", "X-Device-Id", "X-Forwarded-For"} {
		if _, err := get(client, ballotURL, header, http.StatusBadRequest); err != nil {
			return err
		}
	}
	for _, tc := range []struct {
		name, address string
		connect       *http.Client
	}{
		{"wrong hostname", "https://localhost:9443" + endpoint, client},
		{"cleartext", "http://127.0.0.1:9443" + endpoint, client},
		{"untrusted CA", ballotURL, &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: x509.NewCertPool()}}}},
	} {
		response, err := tc.connect.Get(tc.address)
		if err == nil {
			response.Body.Close()
			// Go's TLS listener may return 400 to a cleartext connection.
			if tc.name != "cleartext" || response.StatusCode != http.StatusBadRequest {
				return fmt.Errorf("unexpected success with %s", tc.name)
			}
		}
	}
	fmt.Println("HTTPS PASS: equal public fixture, identity headers rejected, cleartext/wrong hostname/untrusted CA rejected")
	return nil
}

func get(client *http.Client, address, header string, status int) ([]byte, error) {
	request, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	if header != "" {
		request.Header.Set(header, "m1-identity-fixture")
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != status {
		return nil, fmt.Errorf("status %d, expected %d for header %q", response.StatusCode, status, header)
	}
	return io.ReadAll(response.Body)
}
