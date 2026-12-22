tidy:
	go mod tidy

version:
	go run . version

test:
	go test ./... -v

PHONY: tidy version test