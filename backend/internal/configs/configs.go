package configs

import (
	"crypto/rsa"
	"log/slog"
	"os"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

const defaultPort = 6969

// Addr is the address to listen on, from the PORT environment variable
// (default 6969), e.g. ":6969". `make dev-api` sets PORT from .env.
func Addr() string {
	port := defaultPort
	if v := os.Getenv("PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			slog.Error("PORT must be a number from 1 to 65535", "PORT", v)
			os.Exit(1)
		}
		port = p
	}
	return ":" + strconv.Itoa(port)
}

const jwtPrivateKeyPath = "data/keys/private.pem"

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
