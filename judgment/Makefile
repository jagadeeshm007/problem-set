# Judgment track — run from judgment/ (or from the root with T=judgment).
#   make test P=1      grade your FINDINGS.md (review drills 1–3) or run the incident tests (debug drills 4–6)
GO      ?= go
RUN     ?=
V       ?=
PKG      = ./problem_$(P)/...
TESTFLAGS = -race -count=1 -timeout 120s $(if $(V),-v) $(if $(RUN),-run '$(RUN)')

include ../common.mk
.PHONY: test test-all

test: need-p ## grade/run problem P (V=1 shows the score line)
	$(GO) test $(TESTFLAGS) $(PKG)

test-all: ## every problem
	$(GO) test -race -count=1 -timeout 300s ./...
