.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara565-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara565 demo

grafico:
	./bin/ara565 grafico assets/grafico.svg

serve:
	./bin/ara565 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara565 grafico /tmp/ara565-grafico-check.svg
	diff assets/grafico.svg /tmp/ara565-grafico-check.svg
	./bin/ara565 demo > /dev/null
	./bin/ara565 analisar exemplo/carteira.json > /dev/null

clean:
	rm -f bin/.ara565-bin
