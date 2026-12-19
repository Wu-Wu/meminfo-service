<!-- Describe what the PR does, English, completed work only. Link related
     issues. -->

## Test evidence

- [ ] `src/` change: `docker run --rm -v "$PWD/src:/src" -w /src golang:1.26-alpine sh -c 'gofmt -l . && go vet ./... && go test ./...'` and `make lint` pass
- [ ] touched build files (`Pkgfile`, `pkg.yaml`, `internal/base/`, Makefile): `make build && make artifacts` pass locally
- [ ] server behavior change: handler smoke check from CONTRIBUTING.md attached
- [ ] docs-only change: nothing above applies

## Hygiene

- [ ] comments, docs and commit messages are English
- [ ] no secrets, tokens or real credentials (registry credentials live in
      repository secrets only)
- [ ] README updated when it now describes something else
- [ ] scope limited to what this PR says it does
