server:
	go run cmd/server/server.go
client:
	go run cmd/client/client.go
	
build-server:
	go build -o build/server cmd/server/server.go
	
build-client:
	go build -o build/client cmd/client/client.go
	
clean:
	rm -f build/server build/client
	
run:
	./build/server
	./build/client
	