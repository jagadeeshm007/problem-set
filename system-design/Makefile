# System-design track — run from system-design/ (or from the root with T=design).
#   make test P=1      lint problem_1/src/DESIGN.md (structure only; Claude grades the substance)
GO      ?= go
RUN     ?=
V       ?=
PKG      = ./problem_$(P)/...
TESTFLAGS = -count=1 -timeout 120s $(if $(V),-v) $(if $(RUN),-run '$(RUN)')

include ../common.mk
.PHONY: test test-all

test: need-p ## lint design P (V=1 verbose)
	$(GO) test $(TESTFLAGS) $(PKG)

test-all: ## lint every design
	$(GO) test -count=1 -timeout 300s ./...
