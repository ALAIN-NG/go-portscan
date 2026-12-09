.PHONY: build test lab-up lab-down test-integration

build:
	go build -o go-portscan ./cmd/go-portscan

test:
	go test ./...

lab-up:
	docker compose -f testdata/docker-compose.yml up -d --build

lab-down:
	docker compose -f testdata/docker-compose.yml down

# Démarre le lab, lance le test, arrête le lab — même si le test échoue.
test-integration: lab-up
	go test -tags integration -v ./test/integration/ ; status=$$? ; $(MAKE) lab-down ; exit $$status