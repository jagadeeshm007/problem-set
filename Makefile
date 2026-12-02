# Go Prep — run everything from the repo root.
#   make test P=3            run problem 3 tests (race detector on)
#   make test P=3 RUN=LRU    only tests whose name matches regexp "LRU"
#   make progress            pass/fail table for all problems
GO      ?= go
P       ?=
RUN     ?=
V       ?=
TIMEOUT ?= 60s
ARGS    ?=
NAME    ?= alt
PKG      = ./problem_$(P)/...
TESTFLAGS = -race -count=1 -timeout $(TIMEOUT) $(if $(V),-v) $(if $(RUN),-run '$(RUN)')

.DEFAULT_GOAL := help
.PHONY: help need-p test test-all bench cover fuzz vet lint fmt run progress reset attempt save

help: ## list targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "  Most targets need P=<n>, e.g. make test P=1"

need-p:
	@test -n "$(P)" || { echo "error: set P=<problem number>, e.g. make test P=1"; exit 2; }
	@test -d problem_$(P) || { echo "error: problem_$(P) does not exist"; exit 2; }

test: need-p ## run tests for P (RUN=regexp, V=1 verbose)
	$(GO) test $(TESTFLAGS) $(PKG)

test-all: ## run every problem's tests
	$(GO) test -race -count=1 -timeout $(TIMEOUT) ./...

bench: need-p ## run benchmarks for P with allocation stats (RUN=regexp)
	$(GO) test -run '^$$' -bench '$(or $(RUN),.)' -benchmem $(PKG)

cover: need-p ## coverage summary for P (OPEN=1 opens the HTML report)
	$(GO) test -count=1 -coverprofile=cover.out $(PKG) && $(GO) tool cover -func=cover.out | tail -1
	@$(if $(OPEN),$(GO) tool cover -html=cover.out)

fuzz: need-p ## fuzz P for 30s (only problems with Fuzz* tests; RUN=FuzzName)
	$(GO) test -run '^$$' -fuzz '$(or $(RUN),Fuzz)' -fuzztime 30s ./problem_$(P)/src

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

progress: ## pass/fail table for all problems
	@./scripts/progress.sh

reset: need-p ## DISCARD your code for P and restore the starter code (tests are kept)
	@echo "Restoring starter code for problem_$(P) from tag 'stubs' (commit first if you want to keep your version)."
	git restore --source=stubs -- ':(glob)problem_$(P)/src/**/*.go' ':(exclude,glob)problem_$(P)/src/**/*_test.go'

attempt: need-p ## new branch p<P>-<NAME> with P reset, to try a different approach
	git switch -c p$(P)-$(NAME)
	@$(MAKE) --no-print-directory reset P=$(P)

save: need-p ## commit your work on P (MSG="...")
	git add problem_$(P) && git commit -m "problem_$(P): $(or $(MSG),progress)"
