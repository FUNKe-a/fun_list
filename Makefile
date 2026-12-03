include .env
export   # pass the .env values (e.g. PORT) to the commands below

gen-keys:
	mkdir -p backend/keys
	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out backend/keys/private.pem

dev-api:
	cd backend && go run .

dev-web:
	cd frontend && pnpm run dev

# Dev only: create a user "admin" with password "admin" and the admin role.
# Does nothing if a user called "admin" already exists. The server must have
# run once first so the database and tables exist.
make-admin:
	sqlite3 backend/data/data.db "INSERT INTO app_users (username, password_hash, role) VALUES ('admin', '\$$2a\$$10\$$21uJ2hiOaaTcTyTSyrBrEuCOCfgEAhgKdhehQdpbwg6botZxeSgpq', 'admin') ON CONFLICT (username) DO NOTHING; SELECT changes() || ' admin user(s) created';"
