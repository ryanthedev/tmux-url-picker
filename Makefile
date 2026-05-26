.PHONY: build test clean install

BINARY = bin/tmux-url-picker

build: $(BINARY)

$(BINARY): main.go go.mod
	@mkdir -p bin
	go build -o $(BINARY) .

test:
	go test -v -count=1 ./...

clean:
	rm -rf bin/

install: build
	@chmod +x url-picker.tmux scripts/popup.sh
