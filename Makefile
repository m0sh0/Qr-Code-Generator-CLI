tidy:
	go mod tidy

version:
	go run . version

test-cmd:
	go test ./cmd

PHONY: tidy version test-cmd