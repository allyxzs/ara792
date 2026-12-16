.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara792-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara792 demo

grafico:
	./bin/ara792 grafico assets/grafico.svg

serve:
	./bin/ara792 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara792 grafico /tmp/ara792-grafico-check.svg
	diff assets/grafico.svg /tmp/ara792-grafico-check.svg
	./bin/ara792 demo > /dev/null
	./bin/ara792 gerar exemplo/api.json todos > /dev/null
	./bin/ara792 diff exemplo/api.json exemplo/api-v2.json > /dev/null

clean:
	rm -f bin/.ara792-bin
