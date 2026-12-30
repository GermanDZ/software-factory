# The factory's own commands; .claude/factory.yml names them.
GO ?= go
BIN := bin/factory
# This Makefile's directory, so make -f <it> next-id works from any checkout.
HERE := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
P ?= T
# make dist: the release binaries (D-015). VERSION and DIST are overridden on
# the command line only, never from the environment.
VERSION = $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DIST = dist
PLATFORMS := darwin/arm64 linux/amd64

.PHONY: build test test-fast test-race test-times test-churn fuzz lint fmt check smoke stage product-data skills roadmap status next-id dist bench judge-eval clean

build:
	$(GO) build -o $(BIN) ./cmd/factory

# make test, test-fast and test-times run go test lightly (T-109): under
# nice -n 10, at most TEST_P packages at once and TEST_PARALLEL parallel tests
# in each. Go's default for both is GOMAXPROCS, and since nearly every test
# starts git and the factory binary, the whole suite at that width drove the
# owner's machine to a load near 290 and T-097's gate past go test's 10-minute
# package timeout. On an idle machine, override either from the command line
# or the environment: make check TEST_P=8 TEST_PARALLEL=8.
TEST_P ?= 2
TEST_PARALLEL ?= 4
GOTEST = nice -n 10 $(GO) test -count=1 -p $(TEST_P) -parallel $(TEST_PARALLEL)

# The factory binary is built once per run (T-144, D-243): BINRUN makes a
# directory, FACTORY_TEST_BIN_DIR, that internal/testbin builds cmd/factory
# into under a lock the first time a test package asks, and every other
# package runs that build; BINEND removes it, keeping go test's exit status.
# A lone go test, without the variable, builds once per test process. The
# template names TMPDIR, which macOS's mktemp -d alone ignores.
BINRUN = b="$$(mktemp -d "$${TMPDIR:-/tmp}/factory-testbin.XXXXXX")"; export FACTORY_TEST_BIN_DIR="$$b";
BINEND = s=$$?; rm -rf "$${b:?}"; exit $$s

test:
	@$(BINRUN) $(GOTEST) ./...; $(BINEND)

# The loop while working (T-069, D-105): every package go list ./... returns
# but cmd/factory's six command-test packages, which run whole factory
# commands on fixture repositories and take a minute each. A new package is in
# it without editing this file. make check, and so factory gate, still runs
# make test, every package; run it before pushing.
FAST_PKGS = $(shell $(GO) list ./... | grep -v -E '/cmd/factory/(claim|gate|merge|pr|session|status)test$$')

test-fast:
	@$(BINRUN) $(GOTEST) $(or $(FAST_PKGS),$(error go list ./... returned no packages)); $(BINEND)

# The race detector over the packages whose code shares buffers between
# goroutines (T-113, D-210; BUG-018 was such a race in internal/runner):
# make check runs it once, beside make test. The fast packages under -race
# took 179 s against 142 s without it, more than a minute on the gate, so it
# is narrowed to these two, which took 114 s.
RACE_PKGS = ./internal/runner ./internal/state

test-race:
	$(GOTEST) -race $(RACE_PKGS)

# Each package's elapsed seconds, slowest first, then the wall clock (T-085,
# D-152): the same packages and flags as make test (GOTEST), read from go
# test -json.
# A person's and a try's command; make check does not run it. sh has no
# pipefail, so go test's own exit reaches tools/testtimes as its last line;
# the tool fails naming each failed package, or that exit. The wall clock
# starts with the pipeline, before go run builds the tool.
test-times:
	@$(BINRUN) { $(GOTEST) -json ./...; echo "go-test-exit $$?"; } | $(GO) run -C '$(HERE)' ./tools/testtimes -start "$$(date +%s)"; $(BINEND)

# The files make test creates (T-143, D-237): the same packages and flags
# as make test (GOTEST), with TMPDIR a fresh directory removed after and
# FACTORY_TEST_CHURN set, so internal/testgit counts the files each test
# process leaves under its own TMPDIR and prints the count; tools/churn sums
# them per package and fails above its bound. A person's and a try's
# command, like test-times: make check does not run it, since the gate
# would run the suite twice.
test-churn:
	@d="$$(mktemp -d "$${TMPDIR:-/tmp}/factory-churn.XXXXXX")"; $(BINRUN) { TMPDIR="$$d" FACTORY_TEST_CHURN=1 $(GOTEST) -json ./...; echo "go-test-exit $$?"; } | $(GO) run -C '$(HERE)' ./tools/churn; s=$$?; rm -rf "$${d:?}" "$${b:?}"; exit $$s

# Every fuzz target under ./... fuzzed for T, one after another (T-136,
# D-226): make fuzz T=30s. A failing target prints its input's path and the
# command exits non-zero. A person's and a retrospective's command, like
# test-times: make check does not run it, since a timed, random run would fail
# one gate and pass the next; make test runs each target's seeds and the
# inputs kept under testdata/fuzz/.
fuzz:
	@GO='$(GO)' sh $(HERE)/tools/fuzz/fuzz.sh '$(T)'

# staticcheck and deadcode are pinned in go.mod as tools (T-113, D-210; T-135,
# D-225), so go tool runs those versions from the module cache, with no network
# once a first run has downloaded them. deadcode -test lists every function no
# main package and no test reaches, and exits 0 either way: a list fails lint.
lint:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt: $$out"; exit 1; fi
	$(GO) vet ./...
	$(GO) tool staticcheck ./...
	@out="$$($(GO) tool deadcode -test ./...)" || exit 1; if [ -n "$$out" ]; then echo "deadcode: functions nothing reaches:"; echo "$$out"; exit 1; fi

fmt:
	gofmt -w .

check: lint test test-race build

# The smoke command (commands.smoke, T-018): the built binary run against a
# temporary repository; factory gate runs it after the gate.
smoke:
	@sh $(HERE)/tools/smoke/smoke.sh

# The product a study walks (commands.stage, T-082, D-147): the built binary,
# a bare origin and a clone seeded from FACTORY_SEED (docs/process.md, Seeds),
# in FACTORY_STAGE, an empty directory; no source of this repository.
stage:
	@GO='$(GO)' sh $(HERE)/tools/stage/stage.sh

# The product's data after a walk (commands.product_data, T-082, D-147): the
# staged clone's status, its origin's branches and commits, its run log.
product-data:
	@sh $(HERE)/tools/stage/data.sh

# Regenerate skills/ from steps/ (D-002).
skills:
	$(GO) test ./steps -update
	$(GO) test ./steps

# Every item with its derived state; reads origin/main, so fetch first.
roadmap: build
	$(BIN) --fetch --offline status --all

status: build
	$(BIN) --fetch status

# The next free id for P (T, BUG, D): factory next-id, which fetches, then reads
# every local and remote branch's items and decisions, every branch name and
# every worktree (T-012, BUG-004). It reads this repository's adapter, from
# beside this Makefile, for where items and decisions live, and stays silent, so
# $(make next-id P=D) is only the id.
next-id:
	@cd '$(HERE)' && $(GO) build -o $(BIN) ./cmd/factory
	@'$(HERE)$(BIN)' --offline --config '$(HERE).claude/factory.yml' next-id '$(P)'

# One static binary per platform, $(DIST)/factory_<os>_<arch>, with the version
# set as main.version. The names carry no version, so the latest release's
# download URL stays the same. $(DIST)/SHA256SUMS lists this build's binaries
# alone, by bare name, so `shasum -a 256 -c SHA256SUMS` run in $(DIST) checks a
# download (T-114).
dist:
	@mkdir -p '$(DIST)'
	@v='$(VERSION)'; names=; for p in $(PLATFORMS); do \
	  os=$${p%/*}; arch=$${p#*/}; name=factory_$${os}_$${arch}; out='$(DIST)'/$$name; \
	  echo "$$out $$v"; \
	  CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath \
	    -ldflags "-s -w -X main.version=$$v" -o "$$out" ./cmd/factory || exit 1; \
	  names="$$names $$name"; \
	done; \
	cd '$(DIST)' && shasum -a 256 $$names > SHA256SUMS && echo '$(DIST)/SHA256SUMS'

# make bench B=<name>: the pinned benchmark benchmarks/<name> (T-016): a
# fresh repository and origin in O, outside this checkout, from its brief;
# inception and factory run within BUDGET USD and MAX steps. The binary is
# stamped like a release, so the run says which factory it measured.
# B=replay (T-128) re-runs the merged items pinned in
# benchmarks/replay/cases.yml from their merges' first parents, within BUDGET
# for the run and MAX steps a case, and scores each by checks of its item's
# criteria (D-273); ARM=a,b runs the cases once more per arm of benchmarks/replay/arms/
# (D-223). ARM= with another benchmark is refused.
B =
ARM =
O = $(HERE)../software-factory-bench/$(B)-$(shell date -u +%Y%m%dT%H%M%SZ)
BUDGET = 80
MAX = 200
BENCH_DIR = $(HERE)benchmarks
bench:
	@u='usage: make bench B=<name> [O=dir] [BUDGET=usd] [MAX=steps] [ARM=arm,... with B=replay]'; \
	 [ -n '$(B)' ] || { echo "$$u"; exit 2; }; \
	 case '$(B):$(ARM)' in *:|replay:*) ;; *) echo "ARM= runs with B=replay only"; echo "$$u"; exit 2;; esac
	cd '$(HERE)' && $(GO) build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/factory
ifeq ($(B),replay)
	cd '$(HERE)' && $(GO) run ./tools/replay -cases '$(BENCH_DIR)/replay/cases.yml' -module '$(HERE).' -out '$(O)' -budget '$(BUDGET)' -max '$(MAX)' -arms '$(ARM)' -factory '$(HERE)$(BIN)'
else
	cd '$(HERE)' && $(GO) run ./tools/bench -name '$(B)' -benchmarks '$(BENCH_DIR)' -out '$(O)' -budget '$(BUDGET)' -max '$(MAX)' -factory '$(HERE)$(BIN)'
endif

# make judge-eval J=<judge|build> SET=<tune|test> [A=arm,...]: one judge, or
# the build's answer to a finding, measured over one set of
# evals/judges/<J>/<SET>/ (T-056, D-113): each case run by this checkout's
# binary and steps in a clone outside the checkout, and graded; with A=, once
# more per arm of evals/judges/arms/, each in its own clone, beside the
# current step (T-071, D-131); report.json in O, by default
# ../software-factory-judge-eval/<J>-<SET>-<stamp>. BUDGET defaults to 20 USD
# here. A real run spends money; nothing runs it but a person, from a clean
# worktree at a release tag (D-129).
J =
SET =
EVAL_O = $(if $(filter command line,$(origin O)),$(O),$(HERE)../software-factory-judge-eval/$(J)-$(SET)-$(shell date -u +%Y%m%dT%H%M%SZ))
EVAL_BUDGET = $(if $(filter command line,$(origin BUDGET)),$(BUDGET),20)
judge-eval:
	@u='usage: make judge-eval J=<spec|questions|tests|owner|build> SET=<tune|test> [A=arm,...] [O=dir] [BUDGET=usd]'; \
	 case '$(J)' in spec|questions|tests|owner|build) ;; *) echo "$$u"; exit 2;; esac; \
	 case '$(SET)' in tune|test) ;; *) echo "$$u"; exit 2;; esac; \
	 case '$(J):$(A)' in *:|tests:*|build:*) ;; *) echo "arms run with J=tests or J=build only"; echo "$$u"; exit 2;; esac
	cd '$(HERE)' && $(GO) build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/factory
	cd '$(HERE)' && $(GO) run ./tools/judgeeval -evals '$(HERE)evals/judges' -judge '$(J)' -set '$(SET)' -arms '$(A)' -module '$(HERE).' -out '$(EVAL_O)' -budget '$(EVAL_BUDGET)' -factory '$(HERE)$(BIN)'

clean:
	rm -rf bin dist
