# Problem 3 — Production Docker Image + Compose Stack

**DevOps Day 2 · Medium-Hard · ~1h45m** · needs Docker running

## Why this one is for you
Part of the startup-time (9s → 1s) and memory win in your Go rewrite came from what ships in the image.
Interviewers ask: "Walk me through your Dockerfile. Why multi-stage? Why distroless? What's PID 1?
How do you make builds fast and reproducible? How do you keep secrets out of layers?"

## Part A — `src/Dockerfile` (+ `src/.dockerignore`)
Containerize the provided `src/app` (a Go HTTP server). The tests build it with
`docker build --build-arg VERSION=1.2.3 src/` and check that:
- the final image is **< 30 MB** (multi-stage; final stage `gcr.io/distroless/static-debian12:nonroot`, `scratch` or alpine)
- it runs as a **non-root** user and works with `--read-only --cap-drop=ALL`
- `/version` returns `1.2.3` (`-ldflags "-X main.version=${VERSION}"`, `CGO_ENABLED=0`)
- `EXPOSE 8080`, OCI labels `org.opencontainers.image.version` (= VERSION) and `.source`
- `HEALTHCHECK` (the binary has a `-healthcheck` mode, since distroless has no curl)
- **exec-form** `ENTRYPOINT`, so SIGTERM reaches Go and `docker stop` is fast (graceful shutdown)
- `.dockerignore` excludes `.git`, `compose.yaml`, `*.md`

Bonus (not tested, but do it): order layers so `go mod download` is cached; use `--mount=type=cache` for the Go build cache.

## Part B — `src/compose.yaml`
A local dev stack: `app` (built from the Dockerfile) + `db` (`postgres:17.x`).
- `db` has a `pg_isready` healthcheck; `app` waits with `depends_on: {db: {condition: service_healthy}}`
- `DATABASE_URL=postgres://orders:${POSTGRES_PASSWORD}@db:5432/orders?sslmode=disable` (from env, never hard-coded)
- a named volume for `/var/lib/postgresql/data`; don't publish 5432 to the host
- `app` publishes 8080 and has `restart: unless-stopped`

Try it: `cd devops/problem_3/src && POSTGRES_PASSWORD=dev docker compose up --build`

## Concepts
Multi-stage builds · layer caching & ordering · BuildKit cache mounts · static Go binaries (`CGO_ENABLED=0`) ·
distroless vs alpine vs scratch · USER & file ownership · PID 1 and signals · HEALTHCHECK · OCI labels ·
`.dockerignore` & build context · Compose healthchecks/depends_on/volumes/networks

<details><summary>Hint — skeleton</summary>

```dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY app/go.mod ./
RUN go mod download
COPY app/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/orders .

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL ...
COPY --from=build /out/orders /orders
...
```
</details>

## Interview drill
1. Image vs container vs layer. What makes a layer cache miss?
2. Why is running as root in a container dangerous if "it's isolated"?
3. How do you pass a secret at **build** time without it ending up in a layer? (`RUN --mount=type=secret`)
4. `CMD` vs `ENTRYPOINT`, shell form vs exec form.
5. Your container is OOMKilled at 512Mi but Go reports 200MB heap. Where's the rest? (`GOMEMLIMIT`, RSS vs heap, page cache)

## Stretch goals
- Scan the image: `docker run --rm aquasec/trivy image goprep-devops-p3:test`
- Build multi-arch: `docker buildx build --platform linux/amd64,linux/arm64`
- Add an `adminer` service behind a `profiles: [debug]` flag.
