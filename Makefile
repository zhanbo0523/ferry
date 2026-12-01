.PHONY: dev dev-api dev-web build test

# One-command dev: start Go + Vite, then open the local browser.
dev:
	./dev

dev-api:
	go run ./cmd/ferry

dev-web:
	cd web && npm install && npm run dev

test:
	go test ./...

# Production single binary: build the frontend, then embed it into the Go executable.
# Running ./ferry does not auto-open a browser; use ./dev or dev.command for that.
build:
	cd web && npm install && npm run build
	go build -o ferry ./cmd/ferry
