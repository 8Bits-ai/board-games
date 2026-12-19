.PHONY: dev-server dev-web bots test build docker

# Local dev without Firebase: fake auth + in-memory users.
dev-server:
	cd server && AUTH_MODE=dev USER_STORE=memory ALLOWED_ORIGINS='localhost:*,*.local:*,192.168.*.*:*' go run ./cmd/api

# Vite dev server on :5173 (proxies /api and /ws to :8080). Open from your phone via the LAN IP it prints.
dev-web:
	cd web && npm run dev

# Fake players for solo testing: make bots ROOM=ABCDE [N=3]
bots:
	node scripts/bots.mjs $(ROOM) $(or $(N),3)

test:
	cd server && go vet ./... && go test -race ./...
	cd web && npx tsc -b

build:
	cd web && npm run build
	cd server && go build -o api ./cmd/api

docker:
	docker build -t partygames .
