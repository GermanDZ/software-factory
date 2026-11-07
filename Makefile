# The factory's own commands; .claude/factory.yml names them.
GO ?= go
BIN := bin/factory
P ?= T

.PHONY: build test lint fmt check skills roadmap status next-id clean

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

# The next free id for P (T, BUG, D): files and every branch, local and remote.
next-id:
	@git fetch -q origin 2>/dev/null || true
	@{ ls docs/work-items docs/decisions 2>/dev/null; git branch -a --format='%(refname:short)'; } \
	  | grep -oE "(^|[^A-Z])$(P)-[0-9]+" | grep -oE '[0-9]+$$' | sort -n | tail -1 \
	  | awk -v p=$(P) 'END { printf "%s-%03d\n", p, $$1 + 1 }'

clean:
	rm -rf bin dist
