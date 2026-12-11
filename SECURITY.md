# Security Policy

## Reporting a vulnerability

Please use [GitHub private vulnerability
reporting](https://github.com/Wu-Wu/meminfo-service/security/advisories/new)
— do not open a public issue. Single-maintainer project: expect a personal
best-effort response within a few days, no SLA.

## Supported versions

| Version | Supported |
| --- | --- |
| latest release (now `v0.1.6`, `latest`) | ✅ |
| older tags | ❌ as-is; fixes ship as a new tag, no backports without a security reason |

## Scope

In scope:

- the Go service (`src/`): meminfo parsing, the HTTP handler, port
  resolution, server timeouts
- the extension build pipeline: `Pkgfile`, `pkg.yaml`,
  `internal/base/pkg.yaml`, the CI/CD workflow, image publishing
- the Talos service definition (`meminfo.yaml`)

Out of scope (report upstream instead):

- Talos Linux itself and the extension mechanism —
  [siderolabs/talos](https://github.com/siderolabs/talos/security)
- bldr and the pinned siderolabs toolchain images — their own repos
- the Go standard library — [golang/go security
  policy](https://github.com/golang/go/security)

## Security-relevant design

- The endpoint is **unauthenticated** and read-only by design:
  `GET /meminfo` exposes the node's `total`/`avail`/`used` bytes — node
  sizing information. Restrict reachability with firewall rules on the node
  network.
- The server binds `0.0.0.0:<port>` (default `1027`). `PORT` is a placement
  knob for port conflicts, not a security control; monitoring and firewalls
  should target the port each cluster actually uses (README, "Changing the
  port").
- Nothing is persisted or sent anywhere; the only input the handler reads is
  the `/node-meminfo` file mounted by the service definition.
