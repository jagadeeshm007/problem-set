# Claude track — run from claude/ (or from the root with T=claude). Uses uv; lab 6 also needs node.
#   make test P=1            run lab 1's tests
RUN ?=
V   ?=
UV  ?= uv

include ../common.mk
.PHONY: test test-all setup

setup: ## create .venv with pytest
	$(UV) sync

test: need-p ## run lab P's tests (RUN=substring, V=1 verbose)
	$(UV) run pytest problem_$(P) $(if $(V),-v) $(if $(RUN),-k '$(RUN)')

test-all: ## every lab
	$(UV) run pytest
