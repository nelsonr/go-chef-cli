build:
	go test ./cmd
	go build -o chef

test:
	go test -v ./cmd

install: build
	mv chef ~/.local/bin/
