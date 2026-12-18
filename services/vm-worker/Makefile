BIN := fuze
BUILD_DIR := bin
MAIN := ./cmd/fuze

.PHONY: build run clean tidy

build:
	go build -o $(BUILD_DIR)/$(BIN) $(MAIN)

tidy:
	go mod tidy

clean:
	rm -rf $(BUILD_DIR)
