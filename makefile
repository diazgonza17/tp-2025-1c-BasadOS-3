run-all-apps:
	go run ./cpu/cmd/cpu.go ./kernel/cmd/kernel.go ./memory/cmd/memory.go ./io/cmd/io.go

tidy:
	go mod tidy

sync-dependencies:
	go get -u ./..

format:
	go fmt ./...