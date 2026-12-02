# Shared targets for every track. A track Makefile defines `test` (and friends)
# and then does `include ../common.mk`.
#
# Convention in every track:
#   problem_N/src/    YOUR files (reset restores them)
#   tests             provided; never edited by you (`*_test.go` in Go, problem_N/tests/ elsewhere)
P    ?=
NAME ?= alt
MSG  ?=
TRACK := $(notdir $(CURDIR))

.DEFAULT_GOAL := help
.PHONY: help need-p progress reset attempt save

help: ## list targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "  Most targets need P=<n>, e.g. make test P=1"

need-p:
	@test -n "$(P)" || { echo "error: set P=<problem number>, e.g. make test P=1"; exit 2; }
	@test -d problem_$(P) || { echo "error: $(TRACK)/problem_$(P) does not exist"; exit 2; }

progress: ## pass/fail table for every problem in this track
	@../scripts/progress.sh

reset: need-p ## DISCARD your work in problem_P/src and restore the starter files (tests are kept)
	@echo "Restoring $(TRACK)/problem_$(P)/src from tag 'stubs' (commit first to keep your version)."
	git restore --source=stubs -- ':(glob)problem_$(P)/src/**' ':(exclude,glob)problem_$(P)/src/**/*_test.go'

attempt: need-p ## new git branch <track>-p<P>-<NAME> with problem_P reset, to try another approach
	git switch -c $(shell echo $(TRACK) | tr A-Z a-z)-p$(P)-$(NAME)
	@$(MAKE) --no-print-directory reset P=$(P)

save: need-p ## commit your work on problem_P (MSG="...")
	git add problem_$(P) && git commit -m "$(TRACK)/problem_$(P): $(or $(MSG),progress)"
