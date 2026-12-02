package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type domain struct {
	name string
	port string
}

var domains = []domain{{"issuer", "8443"}, {"ballot", "9443"}}

func (d domain) database() string { return "vote_" + d.name }
func (d domain) role() string     { return d.database() + "_app" }

type config struct {
	Domain, Address, Database, TLSCert, TLSKey string
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: m1local <init|wait-ready|check-db> <runtime directory>")
	}
	root, err := filepath.Abs(os.Args[2])
	if err != nil {
		log.Fatal("invalid runtime directory")
	}
	var operation func(string) error
	switch os.Args[1] {
	case "init":
		operation = setup
	case "check-db":
		operation = checkDB
	case "wait-ready":
		operation = waitReady
	default:
		log.Fatal("unknown operation")
	}
	if err := operation(root); err != nil {
		log.Fatal(err)
	}
}

func databaseURL(name, user, password string) string {
	return (&url.URL{
		Scheme: "postgres", Host: "127.0.0.1:55440", Path: "/" + name,
		User: url.UserPassword(user, password), RawQuery: "sslmode=disable",
	}).String()
}

func setup(root string) error {
	secret, err := os.ReadFile(filepath.Join(root, "admin-password"))
	if err != nil {
		return errors.New("local PostgreSQL administrator credentials unavailable")
	}
	password := strings.TrimSpace(string(secret))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgx.Connect(ctx, databaseURL("postgres", "m1admin", password))
	if err != nil {
		return errors.New("local PostgreSQL administrator connection failed")
	}
	defer admin.Close(ctx)
	if err := ensureCertificates(root); err != nil {
		return err
	}
	for _, d := range domains {
		appSecret := make([]byte, 32)
		if _, err := rand.Read(appSecret); err != nil {
			return err
		}
		appPassword := hex.EncodeToString(appSecret)
		if err := prepareDB(ctx, admin, d, password, appPassword); err != nil {
			return err
		}
		data, err := json.MarshalIndent(config{
			Domain: d.name, Address: "127.0.0.1:" + d.port,
			Database: databaseURL(d.database(), d.role(), appPassword),
			TLSCert:  filepath.Join(root, d.name+"-cert.pem"),
			TLSKey:   filepath.Join(root, d.name+"-key.pem"),
		}, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, d.name+".json"), data, 0600); err != nil {
			return err
		}
	}
	return nil
}

func prepareDB(ctx context.Context, admin *pgx.Conn, d domain, adminPassword, appPassword string) error {
	// Identifiers come from the fixed domain definitions. Passwords are generated hex.
	role := pgx.Identifier{d.role()}.Sanitize()
	db := pgx.Identifier{d.database()}.Sanitize()
	var exists bool
	if err := admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname=$1)", d.role()).Scan(&exists); err != nil {
		return errors.New("could not inspect local database roles")
	}
	action := "CREATE ROLE "
	if exists {
		action = "ALTER ROLE "
	}
	if _, err := admin.Exec(ctx, action+role+" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '"+appPassword+"'"); err != nil {
		return errors.New("could not configure local service role")
	}
	if err := admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1)", d.database()).Scan(&exists); err != nil {
		return errors.New("could not inspect local databases")
	}
	if !exists {
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+db); err != nil {
			return errors.New("could not create local service database")
		}
	}
	if _, err := admin.Exec(ctx, "REVOKE ALL ON DATABASE "+db+" FROM PUBLIC"); err != nil {
		return err
	}
	if _, err := admin.Exec(ctx, "GRANT CONNECT ON DATABASE "+db+" TO "+role); err != nil {
		return err
	}
	work, err := pgx.Connect(ctx, databaseURL(d.database(), "m1admin", adminPassword))
	if err != nil {
		return errors.New("could not open local database to seed election")
	}
	defer work.Close(ctx)

	return pgx.BeginFunc(ctx, work, func(tx pgx.Tx) error {
		statements := []string{
			"REVOKE ALL ON SCHEMA public FROM PUBLIC",
			"CREATE TABLE IF NOT EXISTS public.elections (id text PRIMARY KEY, title text NOT NULL, status text NOT NULL CHECK (status = 'DRAFT'), opens_at timestamptz NOT NULL, closes_at timestamptz NOT NULL CHECK (closes_at > opens_at), candidates jsonb NOT NULL CHECK (jsonb_typeof(candidates) = 'array'))",
			"GRANT USAGE ON SCHEMA public TO " + role,
			"GRANT SELECT ON TABLE public.elections TO " + role,
		}
		for _, statement := range statements {
			if _, err := tx.Exec(ctx, statement); err != nil {
				return err
			}
		}
		opens := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
		candidates := []map[string]string{
			{"id": "candidate-a", "name": "Ứng viên A"},
			{"id": "candidate-b", "name": "Ứng viên B"},
		}
		_, err := tx.Exec(ctx, "INSERT INTO public.elections VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO NOTHING",
			"demo-2026", "Bầu đại diện lớp", "DRAFT", opens, opens.Add(8*time.Hour), candidates)
		return err
	})
}

func ensureCertificates(root string) error {
	caPath := filepath.Join(root, "ca.pem")
	paths := []string{caPath}
	for _, d := range domains {
		paths = append(paths, filepath.Join(root, d.name+"-cert.pem"), filepath.Join(root, d.name+"-key.pem"))
	}
	present := 0
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			present++
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if present == len(paths) {
		return nil
	}
	now := time.Now()
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Secure Vote M1 Local CA"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	rootKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, &rootKey.PublicKey, rootKey)
	if err != nil {
		return err
	}
	// CA signer stays in this process. Only public CA material reaches the Android project.
	for i, d := range domains {
		leaf := &x509.Certificate{
			SerialNumber: big.NewInt(int64(i) + 2),
			Subject:      pkix.Name{CommonName: "Secure Vote M1 " + d.name},
			NotBefore:    ca.NotBefore, NotAfter: ca.NotAfter,
			IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("10.0.2.2")},
			KeyUsage:    x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return err
		}
		cert, err := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, rootKey)
		if err != nil {
			return err
		}
		keyDER, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return err
		}
		if err := writePEM(filepath.Join(root, d.name+"-key.pem"), "PRIVATE KEY", keyDER); err != nil {
			return err
		}
		if err := writePEM(filepath.Join(root, d.name+"-cert.pem"), "CERTIFICATE", cert); err != nil {
			return err
		}
	}
	return writePEM(caPath, "CERTIFICATE", der)
}

func writePEM(path, label string, data []byte) error {
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: label, Bytes: data}), 0600)
}
