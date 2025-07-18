sync-dependencies:
	go get -u ./..

format:
	cd ./cpu go fmt cpu/..
	cd ./io go fmt io/..
	cd ./kernel go fmt kernel/..
	cd ./memory go fmt memory/..

delete-logs:
	rm -f ./cpu/cmd/*.log ./io/cmd/*.log ./kernel/cmd/*.log ./memory/cmd/*.log

io-logs:
	nano ./io/cmd/*.log

cpu-logs:
	nano ./cpu/cmd/*.log

kernel-logs:
	nano ./kernel/cmd/*.log

memory-logs:
	nano ./memory/cmd/*.log