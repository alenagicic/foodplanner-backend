build-GoLambdaFunction:
	go build -o bootstrap ./main/main.go
	cp -r ./bootstrap $(ARTIFACTS_DIR)/