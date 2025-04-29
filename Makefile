deps:
	@echo "Downloading Go module dependencies..."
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