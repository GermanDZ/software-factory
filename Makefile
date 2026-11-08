# The factory's own commands; .claude/factory.yml names them.
GO ?= go
BIN := bin/factory
P ?= T
# make dist: the release binaries (D-015). VERSION and DIST are overridden on
# the command line only, never from the environment.
VERSION = $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DIST = dist
PLATFORMS := darwin/arm64 linux/amd64

.PHONY: build test lint fmt check skills roadmap status next-id dist clean

build:
	$(GO) build -o $(BIN) ./cmd/factory

test:
	$(GO) test -count=1 ./...

lint:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt: $$out"; exit 1; fi
	$(GO) vet ./...

fmt:
	gofmt -w .

check: lint test build

# Regenerate skills/ from steps/ (D-002).
skills:
	$(GO) test ./steps -update
	$(GO) test ./steps

# Every item with its derived state; reads origin/main, so fetch first.
roadmap: build
	$(BIN) --fetch --offline status --all

status: build
	$(BIN) --fetch status

# The next free id for P (T, BUG, D): the checkout's items and decisions, every
# branch name, local and remote, and the items and decisions every origin
# branch holds (BUG-004).
next-id:
	@git fetch -q origin 2>/dev/null || true
	@{ ls docs/work-items docs/decisions 2>/dev/null; git branch -a --format='%(refname:short)'; \
	   for r in $$(git for-each-ref --format='%(refname)' refs/remotes/origin); do \
	     git ls-tree --name-only "$$r" -- docs/work-items/ docs/decisions/ 2>/dev/null; \
	   done; } \
	  | grep -oE "(^|[^A-Z])$(P)-[0-9]+" | grep -oE '[0-9]+$$' | sort -n | tail -1 \
	  | awk -v p=$(P) 'END { printf "%s-%03d\n", p, $$1 + 1 }'

# One static binary per platform, $(DIST)/factory_<os>_<arch>, with the version
# set as main.version. The names carry no version, so the latest release's
# download URL stays the same.
dist:
	@mkdir -p '$(DIST)'
	@v='$(VERSION)'; for p in $(PLATFORMS); do \
	  os=$${p%/*}; arch=$${p#*/}; out='$(DIST)'/factory_$${os}_$${arch}; \
	  echo "$$out $$v"; \
	  CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath \
	    -ldflags "-s -w -X main.version=$$v" -o "$$out" ./cmd/factory || exit 1; \
	done

clean:
	rm -rf bin dist
