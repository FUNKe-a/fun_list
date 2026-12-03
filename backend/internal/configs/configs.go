package configs

import (
	"bufio"
	"crypto/rsa"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

const defaultPort = 6969

// LoadEnvFile reads KEY=VALUE lines from path into the environment, if the
// file exists. Variables that are already set win, so `PORT=3000 ./fun_list`
// overrides the file. Blank lines and lines starting with # are skipped.
func LoadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // no .env is fine: everything has a default
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, set := os.LookupEnv(key); !set {
			os.Setenv(key, value)
		}
	}
}

// Addr is the address to listen on, from PORT (default 6969), e.g. ":6969".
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
