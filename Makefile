all:
	echo ok

bench:
	go test -cpu=1 -benchtime="20s" -timeout="60s" -benchmem -run=^$$ -bench 'Benchmark' .


