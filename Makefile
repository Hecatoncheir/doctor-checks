.PHONY: build test
build:
	@mkdir -p checks/dev
	GOOS=wasip1 GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o checks/dev/build-reserve.wasm ./modules/build-reserve

test:
	go test ./...
	go vet ./...
