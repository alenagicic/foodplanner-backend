.PHONY: build build-GoLambdaFunction

build:
	GOOS=linux GOARCH=amd64 go build -o bootstrap main.go

build-GoLambdaFunction: build
	mkdir -p $(ARTIFACTS_DIR)
	cp bootstrap $(ARTIFACTS_DIR)/
