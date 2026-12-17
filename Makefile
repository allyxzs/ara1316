GO := $(shell command -v go 2>/dev/null || echo $$HOME/go-toolchain/bin/go)
.PHONY: build test demo grafico serve assets check clean
build:
	$(GO) build -o bin/.ara1316-bin .
test:
	$(GO) vet ./...
	$(GO) test ./... -count=1
demo:
	./bin/ara1316 demo
grafico:
	./bin/ara1316 grafico assets/grafico.svg
serve:
	./bin/ara1316 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1316 grafico /tmp/ara1316-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1316-grafico-check.svg
	./bin/ara1316 demo > /dev/null
	./bin/ara1316 guide exemplo/arquivo.json > /dev/null
clean:
	rm -f bin/.ara1316-bin
