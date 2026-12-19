# Build meminfo-service Talos system extension with the bldr BuildKit frontend.

# toolchain images, keep in sync with the siderolabs/extensions release for the target Talos minor
TOOLS ?= v1.13.0-16-g38b4a6e
TOOLS_PREFIX ?= ghcr.io/siderolabs

LINT_IMAGE ?= golangci/golangci-lint:v2.16.0

REGISTRY ?= harbor.v.zyxmasta.net
REPOSITORY ?= ci-meminfo
PROJECT ?= meminfo-service
IMAGE_GHCR ?= ghcr.io/wu-wu/$(PROJECT)

TAG := $(shell sed -En 's/^VERSION: *"?([^"]+)"?$$/\1/p' vars.yaml)
IMAGE := $(REGISTRY)/$(REPOSITORY)/$(PROJECT):$(TAG)

ARTIFACTS := _out
TARGET := meminfo-service
LOCAL_ARCH := $(shell uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
SOURCE_DATE_EPOCH ?= $(shell git log -1 --pretty=%ct 2>/dev/null || echo 0)

BUILD := docker buildx build
BUILD_ARGS = --build-arg=TOOLS=$(TOOLS) \
	--build-arg=TOOLS_PREFIX=$(TOOLS_PREFIX) \
	--build-arg=SOURCE_DATE_EPOCH=$(SOURCE_DATE_EPOCH)
COMMON_ARGS = --file=Pkgfile --target=$(TARGET) \
	--provenance=false --sbom=false $(BUILD_ARGS)

.PHONY: all build artifacts arch-build arch-push lint clean

all: build

## build: single-arch (local) image, loaded into the local Docker
build:
	$(BUILD) --load --platform=linux/$(LOCAL_ARCH) $(COMMON_ARGS) --tag=$(IMAGE) .

## artifacts: multi-arch tarballs to $(ARTIFACTS) for inspection/verification
artifacts:
	@mkdir -p $(ARTIFACTS)
	$(BUILD) --platform=linux/amd64 $(COMMON_ARGS) --output=type=docker,dest=$(ARTIFACTS)/meminfo-amd64.tar .
	$(BUILD) --platform=linux/arm64 $(COMMON_ARGS) --output=type=docker,dest=$(ARTIFACTS)/meminfo-arm64.tar .

## arch-build: single-arch image tagged $(OUT_IMAGE), no push (CI validation)
arch-build:
	$(BUILD) --platform=linux/$(ARCH) $(COMMON_ARGS) --tag=$(OUT_IMAGE) .

## arch-push: single-arch image tagged $(OUT_IMAGE) pushed (CI, native runner)
arch-push:
	$(BUILD) --platform=linux/$(ARCH) $(COMMON_ARGS) --tag=$(OUT_IMAGE) --push .

## lint: golangci-lint over src/ (config: .golangci.yml, v2 schema; the Go
## module root is src/, the config is found by upward search from /src/src)
lint:
	docker run --rm -v $(PWD):/src -w /src/src $(LINT_IMAGE) golangci-lint run ./...

clean:
	rm -rf $(ARTIFACTS)
