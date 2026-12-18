.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1916-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1916 demo
grafico:
	./bin/ara1916 grafico assets/grafico.svg
serve:
	./bin/ara1916 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1916 grafico /tmp/ara1916-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1916-grafico-check.svg
	./bin/ara1916 demo > /dev/null
	./bin/ara1916 stock exemplo/caldo.json > /dev/null
clean:
	rm -f bin/.ara1916-bin
