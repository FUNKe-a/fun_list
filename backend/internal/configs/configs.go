package configs

import (
	"crypto/rsa"
	"log/slog"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

const (
	Port = ":8080"
)

const jwtPrivateKeyPath = "keys/private.pem"

func ParseJWTKeys() (*rsa.PrivateKey, *rsa.PublicKey) {
	pemBytes, err := os.ReadFile(jwtPrivateKeyPath)
	if err != nil {
		slog.Error("couldn't read JWT private key (run `make keys`?)",
			"path", jwtPrivateKeyPath, "error", err)
		os.Exit(1)
	}

	priv, err := jwt.ParseRSAPrivateKeyFromPEM(pemBytes)
	if err != nil {
		slog.Error("couldn't parse JWT private key",
			"path", jwtPrivateKeyPath, "error", err)
		os.Exit(1)
	}

	return priv, &priv.PublicKey
}
