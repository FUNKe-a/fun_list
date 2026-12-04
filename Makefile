include .env
export

gen-keys:
	mkdir -p backend/keys
	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out backend/keys/private.pem

dev-api:
	cd backend && go run .

dev-web:
	cd frontend && pnpm run dev

release:
	mkdir release && mkdir release/keys && mkdir release/data
	mkdir release/sqlc && cp -r backend/sqlc/migrations release/sqlc
	cd frontend && pnpm run build
	mkdir release/frontend && cp -r frontend/dist release/frontend
	cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ../release/fun_list .
