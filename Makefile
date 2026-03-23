.PHONY: build test clean

build:
	go build -o bin/api-tutor ./...

test:
	go test ./...

clean:
	rm -rf bin/
