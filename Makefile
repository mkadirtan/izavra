# Izavra — build entrypoints.
#
# macOS TCC kills any process that requests microphone or speech-recognition
# access without a visible usage description (SIGABRT, "Abort trap: 6").
# A .app bundle gets the descriptions from its Info.plist; a bare binary must
# carry them in an embedded __TEXT,__info_plist section. Every binary built
# here goes through one of those two paths — do not build with plain
# `go build` or `go run`, the result will crash on the first record.

APP_NAME   := Izavra
BINARY     := bin/izavra
ENTRYPOINT := ./cmd/izavra
DEV_PLIST  := build/darwin/Info.dev.plist
PROD_PLIST := build/darwin/Info.plist
APP_BUNDLE := dist/$(APP_NAME).app

# The Apple SDK bridge is written in Swift (FoundationModels is Swift-only,
# and the rest follows for consistency), exported as C symbols via @_cdecl
# and statically linked into the cgo adapter (see internal/adapters/apple).
# FoundationModels only exists in the macOS 26+ SDK; pick the first SDK that
# ships it (xcrun default first, then Command Line Tools).
SWIFT_SRCS := internal/adapters/apple/bridge.swift internal/adapters/apple/foundation.swift
SWIFT_LIB  := internal/adapters/apple/libbridge.a
FM_SDK     := $(shell for sdk in "$$(xcrun --show-sdk-path 2>/dev/null)" /Library/Developer/CommandLineTools/SDKs/MacOSX.sdk; do if [ -d "$$sdk/System/Library/Frameworks/FoundationModels.framework" ]; then echo "$$sdk"; break; fi; done)

# The Go link step needs the framework stub too. Linked strongly on purpose:
# a missing SDK fails the build instead of surfacing at runtime.
ifneq ($(FM_SDK),)
export CGO_LDFLAGS := -F$(FM_SDK)/System/Library/Frameworks -framework FoundationModels
endif

# Go pins the external link at macOS 11.0. Below 12.0, ld resolves the Swift
# concurrency runtime to a back-deploy @rpath dylib the app does not bundle,
# and the binary dies at launch with "Library not loaded". Overriding the
# platform version links /usr/lib/swift (an OS component) directly and
# strongly. ld warns "passed two min versions" and uses ours — expected.
# Keep in sync with LSMinimumSystemVersion in build/darwin/*.plist.
MIN_MACOS   := 15.0
FM_SDK_VER  := $(shell plutil -extract MinimalDisplayName raw -o - "$(FM_SDK)/SDKSettings.json" 2>/dev/null || echo $(MIN_MACOS))
PLATFORM_LD := -platform_version,macos,$(MIN_MACOS),$(FM_SDK_VER)

# -Wl,a,b,c is the comma form of `ld -sectcreate __TEXT __info_plist <plist>`;
# it avoids spaces, which do not survive the go -> clang -> ld quoting layers.
EMBED_PLIST := -extldflags=-Wl,-sectcreate,__TEXT,__info_plist,$(DEV_PLIST),$(PLATFORM_LD)

.PHONY: build run app bindings test test-domain test-integration cover fmt vet tidy clean help

$(SWIFT_LIB): $(SWIFT_SRCS)
	@test -n "$(FM_SDK)" || { echo "error: no SDK with FoundationModels found — install Xcode 26+ or Command Line Tools 26+"; exit 1; }
	swiftc -sdk "$(FM_SDK)" -emit-library -static -module-name AppleBridge -o $@ $(SWIFT_SRCS)

build: $(SWIFT_LIB) ## Build dev binary with embedded Info.plist (TCC-safe)
	mkdir -p bin
	go build -ldflags="$(EMBED_PLIST)" -o $(BINARY) $(ENTRYPOINT)

run: app ## Build the .app bundle and launch it
	open $(APP_BUNDLE)

app: $(SWIFT_LIB) ## Assemble a distributable .app bundle in dist/
	mkdir -p $(APP_BUNDLE)/Contents/MacOS $(APP_BUNDLE)/Contents/Resources
	go build -ldflags="-extldflags=-Wl,$(PLATFORM_LD)" -o $(APP_BUNDLE)/Contents/MacOS/$(APP_NAME) $(ENTRYPOINT)
	cp $(PROD_PLIST) $(APP_BUNDLE)/Contents/Info.plist
	printf 'APPL????' > $(APP_BUNDLE)/Contents/PkgInfo
	codesign --force --sign - $(APP_BUNDLE)

bindings: $(SWIFT_LIB) ## Regenerate frontend JS bindings after changing exported Go methods
	wails3 generate bindings -d frontend/bindings $(ENTRYPOINT)

test: ## Run domain, app, and fake tests
	go test ./internal/domain/... ./internal/app/... ./test/fakes/...

test-domain: ## Run domain tests with coverage
	go test -v -cover ./internal/domain/...

test-integration: $(SWIFT_LIB) ## Run macOS integration tests (needs hardware + permissions)
	go test -v ./test/integration/...

cover: ## Domain coverage report
	go test -coverprofile=coverage.out ./internal/domain/...
	go tool cover -func=coverage.out

fmt: ## Format all Go code
	goimports -w .

vet: $(SWIFT_LIB) ## Run go vet across the project
	go vet ./...

tidy: ## Sync go.mod/go.sum
	go mod tidy

clean: ## Remove build artifacts
	rm -rf bin dist coverage.out $(SWIFT_LIB)

help: ## List available targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'
