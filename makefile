tidy:
	go mod tidy

sync-dependencies:
	go get -u ./..

format:
	go fmt ./...