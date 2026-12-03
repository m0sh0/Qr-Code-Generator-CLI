tidy:
	go mod tidy

run:
	go run main.go

version:
	go run . version

PHONY: tidy run version