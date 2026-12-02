# Learning workspace — seven tracks + a capstone, one workflow.
#   make test T=go P=3          (same as: cd goLang && make test P=3)
#   make test T=devops P=5
#   make test T=genai P=1
#   make test T=react P=2
#   make test T=judgment P=1 · T=design P=1 · T=claude P=1
#   make progress               every track, every problem
#   make doctor                 which tools are installed
# T accepts: go | devops | genai | react | judgment | design | claude  (or the folder name)
T ?=
DIR = $(strip \
  $(if $(filter go golang goLang,$(T)),goLang,\
  $(if $(filter devops,$(T)),devops,\
  $(if $(filter genai GenAI ai,$(T)),GenAI,\
  $(if $(filter react,$(T)),react,\
  $(if $(filter judgment review debug,$(T)),judgment,\
  $(if $(filter design sd system-design sysdesign,$(T)),system-design,\
  $(if $(filter claude ai-coding,$(T)),claude))))))))

TRACK_TARGETS := test test-all bench cover fuzz profile lint vet run live reset attempt save watch typecheck frameworks
.DEFAULT_GOAL := help
.PHONY: help progress setup doctor docs docs-dev $(TRACK_TARGETS)

help:
	@sed -n '2,9p' Makefile | sed 's/^# //'
	@echo ""
	@echo "  Root-only targets: progress, setup, doctor, docs, docs-dev"
	@echo "  Track targets (need T=...): $(TRACK_TARGETS)"

$(TRACK_TARGETS):
	@test -n "$(DIR)" || { echo "error: set T=go|devops|genai|react|judgment|design|claude"; exit 2; }
	@$(MAKE) --no-print-directory -C $(DIR) $@

progress: ## all tracks
	@./scripts/progress.sh all

docs: ## build the website (handbook + problems) into website/dist
	cd website && npm ci --no-fund --no-audit && npm run build

docs-dev: ## live-reloading local website at http://localhost:4321/problem-set/
	cd website && npm run dev

setup: ## install dependencies for every track (Go modules, Python venv, npm packages)
	cd goLang && go mod download
	cd devops && go mod download
	cd GenAI && uv sync
	cd react && npm install --no-fund --no-audit
	cd claude && uv sync

doctor: ## show which tools each track needs and whether they're installed
	@for t in go docker kubectl helm terraform minikube kubeconform uv python3 node npm jq git; do \
	  if command -v $$t >/dev/null || test -x "$$(go env GOPATH 2>/dev/null)/bin/$$t"; then s="✅"; else s="❌"; fi; \
	  printf "  %s %s\n" "$$s" "$$t"; done
	@echo "  (devops live labs also need a running cluster: minikube start)"
