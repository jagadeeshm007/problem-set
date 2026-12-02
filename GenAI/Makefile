# GenAI track — run from GenAI/ (or from the root with T=genai). Uses uv (https://docs.astral.sh/uv/).
#   make test P=1            run problem 1's tests
#   make test P=1 RUN=aadhaar   only tests whose name contains "aadhaar"
RUN ?=
V   ?=
UV  ?= uv

include ../common.mk
.PHONY: test test-all setup frameworks lint

setup: ## create .venv with numpy + pytest
	$(UV) sync

frameworks: ## also install LangChain + LangGraph (problem 13)
	$(UV) sync --group frameworks

test: need-p ## run problem P's tests (RUN=substring, V=1 verbose)
	$(UV) run $(if $(filter 13,$(P)),--group frameworks) pytest problem_$(P) $(if $(V),-v) $(if $(RUN),-k '$(RUN)')

test-all: ## run every problem
	$(UV) run --group frameworks pytest

lint: need-p ## ruff (if installed via uvx)
	$(UV)x ruff check problem_$(P)/src
