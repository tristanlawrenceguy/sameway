# Sameway build targets. Windows users without make: see the commands inside each target.

BIN := sameway

# The version this build says it is, which is what auto-update compares
# against the latest release. Only a checkout sitting exactly on a tag
# gets one: anything else is a build from source, and a build from source
# never replaces itself with a release. See internal/update.
VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null | sed 's/^v//')
ifeq ($(VERSION),)
VERSION := dev
endif
LDFLAGS := -X github.com/tristanlawrenceguy/sameway/internal/update.Version=$(VERSION)

.PHONY: build build-small android check test lint tokens golden a11y pages run clean

# What the debt list is held against: it only goes down from here.
BASE ?= origin/main

build:
	go build -ldflags "$(LDFLAGS)" -o bin/$(BIN) ./cmd/sameway

# The same program without Tailscale built in: about a third smaller
# (61 MB for 88) and a far shorter first build. It does everything but
# open on your other devices over a tailnet, and says so if asked to.
build-small:
	go build -tags notailscale -ldflags "$(LDFLAGS)" -o bin/$(BIN) ./cmd/sameway

# Sameway as an Android app (android/README.md): needs the Android SDK
# (ANDROID_HOME) and a JDK as well as Go.
android:
	cd android && ./gradlew assembleDebug -PsamewayVersion=$(VERSION)

check: lint test

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	go run ./tools/check -base $(BASE)

test:
	go test ./...

tokens:
	go run ./tools/tokens

golden:
	UPDATE_GOLDEN=1 go test ./internal/render/...

a11y:
	cd tools/a11y-runner && npm install && npm test

# Live-page tests need a running server with llm.provider: none, e.g. `make run`.
pages:
	cd tools/a11y-runner && npm install && SAMEWAY_URL=http://127.0.0.1:8080 npm run test:pages && SAMEWAY_URL=http://127.0.0.1:8080 npm run test:agent

run: build
	./bin/$(BIN) --workspace examples/workspaces/starter serve

clean:
	rm -rf bin
