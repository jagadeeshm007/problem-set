# Problem 10 — CI/CD with GitHub Actions: Secure Pipelines + OIDC Deploys

**DevOps Day 5 · Medium-Hard · ~1h30m**

## Why this one is for you
You run GitHub Actions CI/CD. Since the 2025 `tj-actions/changed-files` compromise, interviewers ask about
**pipeline supply-chain security**: pinned actions, least-privilege tokens, OIDC instead of static cloud keys,
protected environments, `pull_request_target` dangers. This problem makes you write both pipelines with every one of those controls.

## Task — `src/.github/workflows/`
**`ci.yml`** for a Go service:
- on `push` to `main` and `pull_request` (with `paths-ignore: ['**.md']`); never `pull_request_target`
- top-level `permissions: {contents: read}`; `concurrency` per ref with `cancel-in-progress: true`
- jobs `lint` (golangci-lint), `test` (matrix `go: ['1.24', '1.25']`, `actions/setup-go` with cache, `go test -race ./...`),
  `build` (needs lint+test; builds the Docker image **without pushing**)
- every job has `timeout-minutes` ≤ 30
- **every `uses:` is pinned to a full commit SHA** (`actions/checkout@<40-hex> # v4.2.2`)

**`release.yml`**:
- on tags `v*.*.*`; top-level `permissions: {contents: read}`
- `build-push`: `packages: write`, `id-token: write`; `docker/metadata-action` + `docker/build-push-action` to `ghcr.io` with `provenance: true`
- `deploy`: needs build-push, `environment: production`, `id-token: write`, `aws-actions/configure-aws-credentials` with
  `role-to-assume` (**no AWS keys anywhere**), then `helm upgrade --install ... --atomic --wait --set image.tag=${{ github.ref_name }}`

Find SHAs with: `gh api repos/actions/checkout/git/ref/tags/v4.2.2 --jq .object.sha`, or the release page.
Optional: `go install github.com/rhysd/actionlint/cmd/actionlint@latest` and the tests will also lint.

## Concepts
Triggers & filters · `permissions` / GITHUB_TOKEN scopes · `concurrency` · matrices · caching · job `needs` & outputs ·
environments & protection rules · OIDC federation (GitHub → AWS IAM role trust on `token.actions.githubusercontent.com`) ·
SHA pinning, Dependabot for actions · provenance/SBOM/attestations · script injection via `${{ github.event.* }}`

## Interview drill
1. Why is `pull_request_target` + checking out the PR head dangerous?
2. What does the OIDC trust policy for GitHub Actions look like? What `sub` claim would you restrict to?
3. Script injection: why is `run: echo "${{ github.event.pull_request.title }}"` dangerous, and what's the fix? (pass it via `env:`)
4. How do you make CI fast? (caching, path filters, test sharding, `cancel-in-progress`, smaller images)
5. Blue/green vs canary vs rolling deploys: when would you use Argo Rollouts?

## Stretch
- Add a `govulncheck` job, plus `cosign sign` keyless for the image.
- Rewrite the pipeline as a **Tekton** `Pipeline` + `Task`s (CI that runs *in* Kubernetes).
