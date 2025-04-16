run-all-apps:
	go run ./cpu/cmd/cpu.go
	go run ./kernel/cmd/kernel.go
	go run ./memory/cmd/memory.go
	go run ./io/cmd/io.go

tidy:
	go mod tidy

sync-dependencies:
	go get -u ./..