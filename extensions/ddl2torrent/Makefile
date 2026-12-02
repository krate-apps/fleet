.PHONY: build test pack docs-config
build:
	mkdir -p bin
	go build -trimpath -o bin/ddl2torrent-worker ./cmd/ddl2torrent-worker

test:
	go test ./...

pack:
	bash scripts/pack.sh dist

docs-config:
	python3 scripts/gen-readme-config.py .