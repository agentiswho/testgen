.PHONY: build test test-race coverage fmt vet check install clean
EXE := $(if $(filter Windows_NT,$(OS)),.exe,)
build:
	go build -o dist/testgen$(EXE) ./cmd/testgen
test:
	go test -count=1 ./...
test-race:
	go test -race -count=1 ./...
coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
fmt:
	go fmt ./...
vet:
	go vet ./...
check: vet test test-race
	@test -z "$$(gofmt -l $$(find . -name '*.go'))" || (echo 'Go files require formatting'; exit 1)
install:
	go install ./cmd/testgen
clean:
	rm -rf dist coverage.out testgen testgen.exe
