build:
	go build -o ./bin/codeflow-daemon ./cmd/codeflow/

install:
	sudo mv ./bin/codeflow-daemon /usr/local/bin/