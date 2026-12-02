# Go track — run from goLang/ (or from the root with T=go).
#   make test P=3            run problem 3 tests (race detector on)
#   make test P=3 RUN=LRU    only tests whose name matches regexp "LRU"
GO      ?= go
RUN     ?=
V       ?=
TIMEOUT ?= 60s
ARGS    ?=
PKG      = ./problem_$(P)/...
RACE      = $(if $(wildcard problem_$(P)/.norace),,-race)
TESTFLAGS = $(RACE) -count=1 -timeout $(TIMEOUT) $(if $(V),-v) $(if $(RUN),-run '$(RUN)')

include ../common.mk
.PHONY: test test-all bench cover fuzz profile vet lint fmt run

test: need-p ## run tests for P (RUN=regexp, V=1 verbose)
	$(GO) test $(TESTFLAGS) $(PKG)

test-all: ## run every problem's tests
	$(GO) test -race -count=1 -timeout $(TIMEOUT) ./...

bench: need-p ## run benchmarks for P with allocation stats (RUN=regexp)
	$(GO) test -run '^$$' -bench '$(or $(RUN),.)' -benchmem $(PKG)

cover: need-p ## coverage summary for P (OPEN=1 opens the HTML report)
	$(GO) test -count=1 -coverprofile=cover.out $(PKG) && $(GO) tool cover -func=cover.out | tail -1
	@$(if $(OPEN),$(GO) tool cover -html=cover.out)

fuzz: need-p ## fuzz P for 30s (problems with Fuzz* tests; RUN=FuzzName)
	$(GO) test -run '^$$' -fuzz '$(or $(RUN),Fuzz)' -fuzztime 30s ./problem_$(P)/src

profile: need-p ## CPU+memory profile of P's benchmarks, then open pprof in the browser
	$(GO) test -run '^$$' -bench '$(or $(RUN),.)' -cpuprofile cpu.prof -memprofile mem.prof ./problem_$(P)/src
	$(GO) tool pprof -http=:0 cpu.prof

vet: need-p ## go vet for P
	$(GO) vet $(PKG)

lint: need-p ## gofmt check + vet + golangci-lint (if installed)
	@out=$$(gofmt -l problem_$(P)); test -z "$$out" || { echo "gofmt needed:"; echo "$$out"; exit 1; }
	$(GO) vet $(PKG)
	@if command -v golangci-lint >/dev/null; then golangci-lint run $(PKG); \
	 else echo "(golangci-lint not installed, skipped)"; fi

fmt: ## gofmt -w everything
	gofmt -w .

run: need-p ## run P's binary, if it has one (ARGS="...")
	@test -d problem_$(P)/src/cmd || { echo "problem_$(P) is library-only (no cmd/); use: make test P=$(P)"; exit 2; }
	$(GO) run $$(ls -d ./problem_$(P)/src/cmd/*/ | head -1) $(ARGS)
