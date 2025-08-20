.PHONY: build install clean

# Build the binary
build:
	go build -o gencommit main.go

# Install to /usr/local/bin (requires sudo)
install: build
	sudo cp gencommit /usr/local/bin/
	sudo chmod +x /usr/local/bin/gencommit
	@echo "gencommit installed successfully to /usr/local/bin"
	@echo "You can now use 'gencommit' command from anywhere"

# Install to user's local bin directory (no sudo required)
install-local: build
	mkdir -p ~/.local/bin
	cp gencommit ~/.local/bin/
	chmod +x ~/.local/bin/gencommit
	@echo "gencommit installed successfully to ~/.local/bin"
	@echo "Make sure ~/.local/bin is in your PATH"

# Clean build artifacts
clean:
	rm -f gencommit

# Run the tool locally (for testing)
run: build
	./gencommit

# Get dependencies
deps:
	go mod tidy
	go mod download
