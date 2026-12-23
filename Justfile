export CGO_ENABLED := "0"

set dotenv-load

[private]
default:
    just --list --unsorted

# Install CRDs into the current kubectl context
install-crds: generate
    kubectl apply -f charts/renovate-operator/crd/

# Run the application with flags similar to the production build
run *args: build jsInstall
    cd src && ../dist/native/renovate-operator {{args}}

# Build a native binary with flags similar to the production build
build: generate
    #!/usr/bin/env sh
    VERSION=$(git describe --tags $(git rev-list --tags --max-count=1) 2>/dev/null || echo "dev")
    cd src && go build -tags timetzdata -trimpath -gcflags="all=-l" -ldflags="-s -w -X main.Version=${VERSION}" -o ../dist/native/renovate-operator ./cmd/main.go

# Build binaries for all targets
build-all: build-linux-amd64 build-linux-arm64 build-linux-armv7

# Build binary for target linux-amd64
build-linux-amd64: generate
    cd src && GOOS=linux GOARCH=amd64 go build -tags timetzdata -trimpath -gcflags="all=-l" -ldflags="-s -w" -o ../dist/amd64/renovate-operator ./cmd/main.go

# Build binary for target linux-arm64
build-linux-arm64: generate
    cd src && GOOS=linux GOARCH=arm64 go build -tags timetzdata -trimpath -gcflags="all=-l" -ldflags="-s -w" -o ../dist/arm64/renovate-operator ./cmd/main.go

# Build binary for target linux-armv7
build-linux-armv7: generate
    cd src && GOOS=linux GOARCH=arm GOARM=7 go build -tags timetzdata -trimpath -gcflags="all=-l" -ldflags="-s -w" -o ../dist/armv7/renovate-operator ./cmd/main.go

# Install tools used by go generate
_install_controller_gen:
    go install sigs.k8s.io/controller-tools/cmd/controller-gen@latest

# Execute go generate
generate: _install_controller_gen
    $(go env GOPATH)/bin/controller-gen crd paths=./src/... output:crd:dir=charts/renovate-operator/crd

# Regenerate the Helm chart README from the values.yaml comments
helm-docs:
    helm-docs --chart-search-root charts/renovate-operator

# Run tests and linters for quick iteration locally.
check: generate golangci-lint test-unit test-integration test-helm

# Execute unit tests
test-unit: generate
    cd src && go run gotest.tools/gotestsum@latest --format="testname" --hide-summary="skipped" --format-hide-empty-pkg --rerun-fails="0" -- -count=1 ./...

# Execute helm unit tests
test-helm:
    helm unittest ./charts/renovate-operator/ --file "unittests/**/*.yaml"

# Execute the over-the-wire webhook signing-token integration test (see src/integration/README.md)
test-integration:
    cd src && go test -tags integration -count=1 -v ./integration/...

# Serve the frontend with mock data for manual UI work, no cluster needed.
# Override the fixture size with MOCK_JOB_COUNT / MOCK_PROJECTS_PER_JOB.
# Runs on its own port so a dev server left running never collides with test-ui.
ui-dev: jsInstall
    cd tests/ui && MOCK_API=1 STATIC_FRONTEND_PORT=8098 node staticFrontendServer.mjs

# Execute the browser tests for the static frontend (see tests/ui/README.md)
test-ui *args: jsInstall
    #!/usr/bin/env sh
    set -e
    cd tests/ui
    [ -d node_modules ] || npm ci
    npx playwright install chromium > /dev/null
    npx playwright test {{args}}

# Run the browser tests against the pages from another revision, to confirm a
# spec really fails without the change it covers (e.g. `just test-ui-baseline HEAD`)
test-ui-baseline revision *args: jsInstall
    #!/usr/bin/env sh
    set -e
    mkdir -p tests/ui/.baseline
    git show {{revision}}:src/static/index.html > tests/ui/.baseline/index.html
    git show {{revision}}:src/static/pages/logs.html > tests/ui/.baseline/logs.html
    cd tests/ui
    [ -d node_modules ] || npm ci
    npx playwright install chromium > /dev/null
    INDEX_HTML_PATH="$PWD/.baseline/index.html" LOGS_HTML_PATH="$PWD/.baseline/logs.html" \
        STATIC_FRONTEND_PORT=8100 npx playwright test {{args}}

# Execute golangci-lint
golangci-lint: generate
    cd src && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run --config=.golangci.yml '--timeout=1h' ./...


# Install JS dependencies
jsInstall:
    #!/usr/bin/env sh
    set -e
    mkdir -p src/static/js
    echo "Downloading Tailwind CSS..."
    curl -s -L -o src/static/js/tailwind.min.js "https://cdn.tailwindcss.com"
    echo "Downloading Babel Standalone..."
    curl -s -L -o src/static/js/babel.min.js "https://unpkg.com/@babel/standalone@8.0.1/babel.min.js"
    echo "Bundling React 19 and Floating UI..."
    BUNDLE_DIR=$(mktemp -d)
    npm install --prefix "$BUNDLE_DIR" "react@19.3.1" "react-dom@19.3.1" "@floating-ui/dom@1.8.0" esbuild --save=false --silent
    echo "import React from 'react'; import { createRoot } from 'react-dom/client'; import { createPortal } from 'react-dom'; export { React, createRoot, createPortal };" > "$BUNDLE_DIR/react.entry.mjs"
    # The production build, as the Dockerfile ships, so `just ui-dev` and
    # `just test-ui` run the React the image serves.
    "$BUNDLE_DIR/node_modules/.bin/esbuild" "$BUNDLE_DIR/react.entry.mjs" \
        --bundle --format=esm --log-level=silent \
        --define:process.env.NODE_ENV='"production"' --minify \
        --outfile=src/static/js/react-bundle.esm.js
    echo "export { computePosition, autoUpdate, offset, flip, shift } from '@floating-ui/dom';" > "$BUNDLE_DIR/floating-ui.entry.mjs"
    "$BUNDLE_DIR/node_modules/.bin/esbuild" "$BUNDLE_DIR/floating-ui.entry.mjs" \
        --bundle --format=esm --log-level=silent \
        --define:process.env.NODE_ENV='"production"' --minify \
        --outfile=src/static/js/floating-ui.esm.js
    rm -rf "$BUNDLE_DIR"
    echo "All JavaScript dependencies ready!"

# Build a multi-arch container image as a local manifest list
docker-build image platforms="linux/amd64,linux/arm64":
    #!/usr/bin/env sh
    set -e
    VERSION=$(git describe --tags $(git rev-list --tags --max-count=1) 2>/dev/null || echo "dev")
    # A stale manifest of the same name would accumulate the previous run's architectures.
    podman manifest rm {{image}} 2>/dev/null || true
    set -x
    podman build --platform {{platforms}} --manifest {{image}} \
        --build-arg VERSION=${VERSION} \
        -f ./Dockerfile .
    podman manifest inspect {{image}}

# Build and push a multi-arch container image
docker-push image platforms="linux/amd64,linux/arm64": (docker-build image platforms)
    podman manifest push --all {{image}}
