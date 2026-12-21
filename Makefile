tidy:
	go mod tidy

version:
	go run . version

test-cmd:
	go test ./cmd

test-util:
	go test ./util

PHONY: tidy version test-cmd test-util