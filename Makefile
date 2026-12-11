# Version déduite du dernier tag Git (ex. v1.0.0 → 1.0.0), sinon l'identifiant du commit.
VERSION ?= $(shell git describe --tags --always --dirty | sed 's/^v//')
LDFLAGS := -s -w -X main.version=$(VERSION)
PKG     := ./cmd/go-portscan
BUILD   := CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)"

.PHONY: build test lab-up lab-down test-integration dist clean

build:
	$(BUILD) -o go-portscan $(PKG)

test:
	go test ./...

lab-up:
	docker compose -f testdata/docker-compose.yml up -d --build

lab-down:
	docker compose -f testdata/docker-compose.yml down

# Démarre le lab, lance le test, arrête le lab — même si le test échoue.
test-integration: lab-up
	go test -tags integration -v ./test/integration/ ; status=$$? ; $(MAKE) lab-down ; exit $$status

# Binaires de la release + empreintes SHA-256.
dist: clean
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 $(BUILD) -o dist/go-portscan-linux-amd64       $(PKG)
	GOOS=linux   GOARCH=arm64 $(BUILD) -o dist/go-portscan-linux-arm64       $(PKG)
	GOOS=windows GOARCH=amd64 $(BUILD) -o dist/go-portscan-windows-amd64.exe $(PKG)
	GOOS=darwin  GOARCH=arm64 $(BUILD) -o dist/go-portscan-darwin-arm64      $(PKG)
	cd dist && sha256sum go-portscan-* > SHA256SUMS.txt
	@echo "Version $(VERSION) :" && ls -lh dist

clean:
	rm -rf dist go-portscan