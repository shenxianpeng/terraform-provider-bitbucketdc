default: fmt lint build test

build:
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s ./...

# Needs BITBUCKET_DC_URL, BITBUCKET_DC_TOKEN, BITBUCKET_DC_TEST_PROJECT and
# BITBUCKET_DC_TEST_GROUP pointing at a throwaway Bitbucket Data Center instance.
testacc:
	TF_ACC=1 go test -v -cover -timeout 30m ./...

.PHONY: default build install lint fmt test testacc
