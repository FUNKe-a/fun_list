include .env

gen-keys:
	mkdir -p backend/keys
	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out backend/keys/private.pem

dev-api:
	cd backend && go run .

dev-web:
	cd frontend && pnpm run dev

# Make an existing user an admin (the first admin has to be made this way):
#   make make-admin NAME=someuser
make-admin:
	@test -n "$(NAME)" || (echo "usage: make make-admin NAME=<username>" && exit 1)
	sqlite3 backend/data/data.db "UPDATE app_users SET role = 'admin' WHERE username = '$(NAME)'; SELECT changes() || ' user(s) updated';"
