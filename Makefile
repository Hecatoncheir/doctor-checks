.PHONY: build test
EXTRAS := dev.toolchains dev.git-lfs dev.mobile dev.containers dev.caches \
          gaming.steam gaming.runtime gaming.vulkan gaming.shaders ai.compute ai.ollama ai.models ai.duplicates
WASI := GOOS=wasip1 GOARCH=wasm go build -trimpath -buildvcs=false

build: checks/dev/build-reserve.wasm $(EXTRAS)

checks/dev/build-reserve.wasm: modules/build-reserve/main.go go.mod
	@mkdir -p checks/dev
	$(WASI) -ldflags="-s -w" -o $@ ./modules/build-reserve

.PHONY: $(EXTRAS)
$(EXTRAS):
	@mkdir -p checks/$(word 1,$(subst ., ,$@))
	$(WASI) -ldflags="-s -w -X main.id=$@" -o checks/$(subst .,/,$@).wasm ./modules/workstation

test:
	go test ./...
	go vet ./...
