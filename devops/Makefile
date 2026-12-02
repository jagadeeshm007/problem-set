# DevOps / SRE track — run from devops/ (or from the root with T=devops).
#   make test P=4            static + tool-based checks for problem 4
#   make test P=4 RUN=Probe  only tests matching "Probe"
#   make live P=4            (optional) apply to a local cluster: minikube start first
RUN     ?=
V       ?=
TIMEOUT ?= 600s

include ../common.mk
.PHONY: test test-all live lint

test: need-p ## run problem P's checks (RUN=regexp, V=1 verbose)
	go test -count=1 -timeout $(TIMEOUT) $(if $(V),-v) $(if $(RUN),-run '$(RUN)') ./problem_$(P)/...

test-all: ## run every problem's checks
	go test -count=1 -timeout $(TIMEOUT) ./...

live: need-p ## optional hands-on lab against minikube/kind (only problems with tests/live.sh)
	@test -x problem_$(P)/tests/live.sh || { echo "problem_$(P) has no live lab"; exit 2; }
	problem_$(P)/tests/live.sh

lint: need-p ## go vet for the Go-based problems
	go vet ./problem_$(P)/...
