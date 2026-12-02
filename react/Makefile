# React track — run from react/ (or from the root with T=react).
#   make test P=3              vitest for problem 3
#   make test P=3 RUN=optimistic   only tests whose name contains "optimistic"
#   make watch P=3             re-run on save
RUN ?=

include ../common.mk
.PHONY: setup test test-all watch typecheck

setup: ## npm install
	npm install --no-fund --no-audit

test: need-p ## run problem P's tests (RUN=name filter)
	npx vitest run problem_$(P) $(if $(RUN),-t '$(RUN)')

watch: need-p ## watch mode for problem P
	npx vitest problem_$(P)

test-all: ## run every problem
	npx vitest run

typecheck: ## TypeScript type-check everything
	npx tsc --noEmit
