include .env

gen-keys:
	mkdir -p backend/keys
	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out backend/keys/private.pem

dev-api:
	cd backend && go run .

dev-web:
	cd frontend && pnpm run dev
