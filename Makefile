BINARY := pdx-flag-builder
PACKAGE := ./cmd/pdx-flag-builder

ifeq ($(OS),Windows_NT)
	BINARY_NAME := $(BINARY).exe
	PLATFORM := windows
else
	BINARY_NAME := $(BINARY)
ifeq ($(shell uname -s),Darwin)
	PLATFORM := macos
else
	PLATFORM := linux
endif
endif

OUTPUT := bin/$(PLATFORM)/$(BINARY_NAME)

.PHONY: build release msix app run test uitest vet fmt tidy clean


## build: compile a development binary
build:
	go build -o $(OUTPUT) $(PACKAGE)

## release: compile an optimised binary without a console window on Windows
release:
ifeq ($(OS),Windows_NT)
	go build -trimpath -ldflags "-s -w -H windowsgui" -o $(OUTPUT) $(PACKAGE)
else
	go build -trimpath -ldflags "-s -w" -o $(OUTPUT) $(PACKAGE)
endif

## msix: pack a Microsoft Store package into bin/msix; Windows only, needs the Windows SDK
msix:
	powershell -NoProfile -ExecutionPolicy Bypass -File packaging/msix/build-msix.ps1

## app: build the application for macOS, for Apple silicon and Intel; needs a Mac
app:
	packaging/macos/build-app.sh

## run: build and start the application
run: build
	$(OUTPUT)

test:
	go test ./...

## uitest: drive the real application in a hidden window; needs a display
uitest:
	go test -tags uitest -count=1 ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
