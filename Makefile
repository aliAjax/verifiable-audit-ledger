.PHONY: fmt vet test run migrate-up compose-up compose-down lines
fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
vet:
	go vet ./...
test:
	CGO_ENABLED=0 go test ./...
run:
	go run ./cmd/server
migrate-up:
	go run ./cmd/server -migrate-only
compose-up:
	docker compose up -d postgres
compose-down:
	docker compose down
lines:
	find . -name '*.go' ! -name '*_test.go' ! -path './vendor/*' -print0 | xargs -0 awk 'NF && $$1 !~ /^\/\//' | wc -l
