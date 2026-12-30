.PHONY: install web-install admin-install web-dev admin-dev server-dev web-build admin-build server-build test build docker-build docker-up

install: web-install admin-install

web-install:
	cd web && pnpm install --frozen-lockfile

admin-install:
	cd admin && pnpm install --frozen-lockfile

web-dev:
	cd web && pnpm run dev

admin-dev:
	cd admin && pnpm run dev

server-dev:
	@sqlite="$(CURDIR)/data/app.db"; mkdir -p "$(CURDIR)/data"; if [ -n "$$ENCRYPTION_KEY" ]; then key="$$ENCRYPTION_KEY"; elif [ -f deploy/.env ]; then key=$$(sed -n 's/^ENCRYPTION_KEY=//p' deploy/.env | head -n 1); else key=""; fi; \
	alipay_app_id="$$ALIPAY_APP_ID"; alipay_private_key="$$ALIPAY_PRIVATE_KEY"; alipay_public_key="$$ALIPAY_PUBLIC_KEY"; public_url="$$APP_PUBLIC_URL"; alipay_gateway="$$ALIPAY_GATEWAY"; \
	if [ -f deploy/.env ]; then \
		[ -n "$$alipay_app_id" ] || alipay_app_id=$$(sed -n 's/^ALIPAY_APP_ID=//p' deploy/.env | head -n 1); \
		[ -n "$$alipay_private_key" ] || alipay_private_key=$$(sed -n 's/^ALIPAY_PRIVATE_KEY=//p' deploy/.env | head -n 1); \
		[ -n "$$alipay_public_key" ] || alipay_public_key=$$(sed -n 's/^ALIPAY_PUBLIC_KEY=//p' deploy/.env | head -n 1); \
		[ -n "$$public_url" ] || public_url=$$(sed -n 's/^APP_PUBLIC_URL=//p' deploy/.env | head -n 1); \
		[ -n "$$alipay_gateway" ] || alipay_gateway=$$(sed -n 's/^ALIPAY_GATEWAY=//p' deploy/.env | head -n 1); \
	fi; \
	cd server && SQLITE_PATH="$$sqlite" ENCRYPTION_KEY="$$key" ALIPAY_APP_ID="$$alipay_app_id" ALIPAY_PRIVATE_KEY="$$alipay_private_key" ALIPAY_PUBLIC_KEY="$$alipay_public_key" APP_PUBLIC_URL="$$public_url" ALIPAY_GATEWAY="$$alipay_gateway" go run ./cmd/server

web-build:
	cd web && pnpm run typecheck && pnpm run build

admin-build:
	cd admin && pnpm run typecheck && pnpm run build

server-build:
	cd server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/server

test:
	cd server && go test ./...

build: web-build admin-build server-build

docker-build:
	docker build --platform linux/amd64 -t easygeo:latest .

docker-up:
	cp -n deploy/.env.example deploy/.env 2>/dev/null || true
	docker compose --env-file deploy/.env -f deploy/docker-compose.yml up -d
