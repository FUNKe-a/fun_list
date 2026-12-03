include .env
export

gen-keys:
	mkdir -p backend/keys
	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out backend/keys/private.pem

dev-api:
	cd backend && go run .

dev-web:
	cd frontend && pnpm run dev

# create admin account. admin: admin
make-admin:
	sqlite3 backend/data/data.db "INSERT INTO app_users (username, password_hash, role) VALUES ('admin', '\$$2a\$$10\$$21uJ2hiOaaTcTyTSyrBrEuCOCfgEAhgKdhehQdpbwg6botZxeSgpq', 'admin') ON CONFLICT (username) DO NOTHING; SELECT changes() || ' admin user(s) created';"
