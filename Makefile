BINARY := agent-file-preview
MODULE := github.com/MashellHan/agent-file-preview

.PHONY: build clean test install hook

build:
	go build -o $(BINARY) .

clean:
	rm -f $(BINARY)

test:
	go test -race -cover ./...

install: build
	cp $(BINARY) /usr/local/bin/$(BINARY)

hook:
	./scripts/install-hook.sh
