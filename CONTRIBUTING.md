# Contributing

Thanks for taking the time! For anything that changes behavior (new endpoints,
config knobs, packaging), please open an issue first to agree on the design.

## Development setup

Docker with buildx and `make` are the whole toolchain — the Go compiler is
pinned inside the build (`TOOLS` in the Makefile, mirroring a
siderolabs/extensions release), and `src/go.mod` must stay aligned with it.
No host Go installation is needed.

## Build and test

```bash
make build      # single-arch (local) image; the bldr test step runs
                # gofmt/vet/unit tests as part of the build
make artifacts  # _out/meminfo-{amd64,arm64}.tar for inspection
```

Unit tests and lint without the full image build:

```bash
docker run --rm -v "$PWD/src:/src" -w /src golang:1.26-alpine \
  sh -c 'gofmt -l . && go vet ./... && go test ./...'
make lint   # golangci-lint (golangci/golangci-lint:v2.16.0 in docker, config .golangci.yml)
```

`make build` never pushes anywhere; the default `REGISTRY`/`REPOSITORY` are
just the local tag name and can be overridden freely. Images are published
solely by the release workflow — publishing from a workstation is not
supported.

The HTTP handler is not covered by unit tests (the `/meminfo` path is fixed
and the input file is mounted by the service definition), so check it against
a real container:

```bash
docker run --rm -v "$PWD/src:/src" -w /src \
  -v /proc/meminfo:/node-meminfo:ro golang:1.26-alpine \
  sh -c 'go build -o /tmp/meminfo . ; /tmp/meminfo & sleep 1; wget -qO- localhost:1027/meminfo'
```

Expect HTTP 200, `application/json`, values in bytes (`MemTotal`/`MemAvailable`
in kB times 1024). Reach the port from the host only via an explicit `-p`
(macOS has no route to the container bridge IP).

## Conventions

- English everywhere: commits, code comments, docs, PR bodies.
- Work on a branch and open a PR against `main`; no direct pushes.
- Keep the change scoped to what the PR says it does.
- No real secrets, tokens or credentials in files, commits or logs.
- Releases are tag-driven by the maintainer (a `VERSION` bump PR for
  `vars.yaml`, then a tag, then the workflow does the rest); never push
  images by hand.

## Known gotchas

- The CI `version-check` job asserts the tag equals `VERSION` in `vars.yaml`;
  version bumps are separate small PRs from a `chore/bump-vX.Y.Z` branch.
- Verify server behavior changes against the actual container, not only unit
  tests: measurements have caught surprises the tests did not model (e.g.
  with `IdleTimeout` unset, idle keep-alive connections are never closed).
- `PORT` is a placement knob for port conflicts, not a security control —
  see SECURITY.md.
