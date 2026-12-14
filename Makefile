.PHONY: test demo grafico build serve clean

test:
	go vet ./...
	go test ./...

demo:
	./bin/ara417 demo

grafico:
	./bin/ara417 grafico > assets/grafico.svg

build:
	mkdir -p build
	go build -o build/ara417 .

serve:
	./bin/ara417 serve

clean:
	rm -rf build
