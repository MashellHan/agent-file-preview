BINARY := agent-file-preview
MODULE := github.com/MashellHan/agent-file-preview
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

.PHONY: build clean test install hook

build:
	go build $(LDFLAGS) -o $(BINARY) .

clean:
	rm -f $(BINARY)

test:
	go test -race -cover ./...

install: build
	install -m 755 $(BINARY) $(GOPATH)/bin/$(BINARY)

hook:
	./scripts/install-hook.sh
