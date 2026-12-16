.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara210-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara210 demo

grafico:
	./bin/ara210 grafico assets/grafico.svg

serve:
	./bin/ara210 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara210 grafico /tmp/ara210-grafico-check.svg
	diff assets/grafico.svg /tmp/ara210-grafico-check.svg
	./bin/ara210 demo > /dev/null
	./bin/ara210 analisar exemplo/calendario.json > /dev/null

clean:
	rm -f bin/.ara210-bin
