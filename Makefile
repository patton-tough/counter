build:
	go build -o cmd/counter
run: build
	./cmd/counter
test:
	go test .
