.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2076-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2076 demo
grafico:
	./bin/ara2076 grafico assets/grafico.svg
serve:
	./bin/ara2076 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2076 grafico /tmp/ara2076-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2076-grafico-check.svg
	./bin/ara2076 demo > /dev/null
	./bin/ara2076 notebook exemplo/mercado.json > /dev/null
	./bin/ara2076 --version
clean:
	rm -f bin/.ara2076-bin
