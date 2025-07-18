tidy:
	go mod tidy

sync-dependencies:
	go get -u ./..

format:
	cd ./cpu go fmt cpu/..
	cd ./io go fmt io/..
	cd ./kernel go fmt kernel/..
	cd ./memory go fmt memory/..

delete-logs:
	rm -f ./cpu/cmd/*.log ./io/cmd/*.log ./kernel/cmd/*.log ./memory/cmd/*.log