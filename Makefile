BINARY := portscan
PKG := ./cmd/portscan
BIN_DIR := bin

.PHONY: all build run-web test vet fmt fmt-check check clean

all: check build

build:
	go build -o $(BIN_DIR)/$(BINARY) $(PKG)

run-web: build
	$(BIN_DIR)/$(BINARY) -web

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "These files need gofmt:"; echo "$$unformatted"; exit 1; \
	fi

# What CI runs.
check: fmt-check vet test

clean:
	rm -rf $(BIN_DIR)
