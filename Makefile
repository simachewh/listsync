deps:
	@echo "Downloading Go module dependencies..."
	@go get github.com/joho/godotenv
	@go get github.com/zmb3/spotify/v2/auth
	@go get github.com/gin-gonic/gin
	@go mod tidy

run: deps
	@echo "Running listsync..."
	@go run main.go

build: deps
	@echo "Building listsync binary..."
	@go build -o ./out/listsync.bin main.go

test:
	@echo "Running tests..."
	@go test ./...

clean:
	@echo "Cleaning up..."
	@rm -rf out
