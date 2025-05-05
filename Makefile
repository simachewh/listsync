deps:
	@echo "Downloading Go module dependencies..."
	@go get github.com/joho/godotenv
	@go get github.com/zmb3/spotify/v2/auth
	@go mod tidy

run: deps
	@echo "Running tunesync..."
	@go run main.go

build: deps
	@echo "Building tunesync binary..."
	@go build -o tunesync

clean:
	@echo "Cleaning up..."
	@rm -f tunesync