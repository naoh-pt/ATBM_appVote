package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/cloudflare/circl/blindsign/blindrsa"
)

type request struct {
	PrivateKey []byte
	Blinded    []byte
	P          []byte
	Q          []byte
	N          []byte
	D          []byte
}

func main() {
	operation := sign
	if len(os.Args) == 2 && os.Args[1] == "open-envelope" {
		operation = openEnvelope
	}
	if err := operation(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func openEnvelope() error {
	var input struct {
		PrivateKey []byte
		Wrapped    []byte
		IV         []byte
		Sealed     []byte
		AAD        []byte
	}
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		return err
	}
	key, err := x509.ParsePKCS1PrivateKey(input.PrivateKey)
	if err != nil {
		return err
	}
	dataKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, key, input.Wrapped, nil)
	if err != nil {
		return err
	}
	defer clear(dataKey)
	block, err := aes.NewCipher(dataKey)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	if len(input.IV) != gcm.NonceSize() {
		return fmt.Errorf("incorrect IV size")
	}
	plaintext, err := gcm.Open(nil, input.IV, input.Sealed, input.AAD)
	if err != nil {
		return err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(plaintext))
	return nil
}

func sign() error {
	var input request
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		return err
	}
	var key *rsa.PrivateKey
	if len(input.PrivateKey) == 0 {
		key = &rsa.PrivateKey{
			PublicKey: rsa.PublicKey{N: new(big.Int).SetBytes(input.N), E: 65537},
			D:         new(big.Int).SetBytes(input.D),
			Primes:    []*big.Int{new(big.Int).SetBytes(input.P), new(big.Int).SetBytes(input.Q)},
		}
		if err := key.Validate(); err != nil {
			return err
		}
	} else {
		var err error
		key, err = x509.ParsePKCS1PrivateKey(input.PrivateKey)
		if err != nil {
			return err
		}
	}
	signature, err := blindrsa.NewSigner(key).BlindSign(input.Blinded)
	if err != nil {
		return err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(signature))
	return nil
}
