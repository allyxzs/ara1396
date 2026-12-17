.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1396-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1396 demo
grafico:
	./bin/ara1396 grafico assets/grafico.svg
serve:
	./bin/ara1396 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1396 grafico .grafico-check.svg && diff assets/grafico.svg .grafico-check.svg; s=$$?; rm -f .grafico-check.svg; [ $$s -eq 0 ]
	./bin/ara1396 demo > /dev/null
	./bin/ara1396 guide exemplo/marcos.json > /dev/null
clean:
	rm -f bin/.ara1396-bin .grafico-check.svg
