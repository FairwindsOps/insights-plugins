# Changelog

## 0.0.44
* Bump indirect libraries dependencies

## 0.0.43
* Bump indirect libraries dependencies

## 0.0.42
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.59.1
* Bump library google.golang.org/grpc to v1.86.0

## 0.0.41
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.59.0
* Bump library google.golang.org/grpc to v1.85.1
* Bump indirect libraries dependencies

## 0.0.40
* Bump dependencies

## 0.0.39
* Bump indirect libraries dependencies

## 0.0.38
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.58.1
* Bump indirect libraries dependencies

## 0.0.37
* Bump indirect libraries dependencies

## 0.0.36
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`)

## 0.0.35
* Bump indirect libraries dependencies

## 0.0.34
* Bump dependencies

## 0.0.33
* Bump indirect libraries dependencies

## 0.0.32
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.0.31
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.58.0
* Bump indirect libraries dependencies

## 0.0.30
* Bump dependencies

## 0.0.29
* Bump indirect libraries dependencies

## 0.0.28
* Bump library google.golang.org/grpc to v1.85.0
* Bump indirect libraries dependencies

## 0.0.27
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.0.26
* Bump indirect libraries dependencies

## 0.0.25
* Update Go module directive to 1.27.2

## 0.0.24
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.57.0

## 0.0.23
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.56.2
* Bump indirect libraries dependencies

## 0.0.22
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.56.1
* Bump indirect libraries dependencies

## 0.0.21
* Bump library google.golang.org/grpc to v1.84.0
* Bump indirect libraries dependencies

## 0.0.20
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.

## 0.0.19
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.56.0
* Bump indirect libraries dependencies

## 0.0.18
* Bump library google.golang.org/grpc to v1.83.2
* Bump indirect libraries dependencies

## 0.0.17
* Bump library google.golang.org/grpc to v1.83.1
* Bump indirect libraries dependencies

## 0.0.16
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.0.15
* Bump dependencies

## 0.0.14
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.0.13
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.54.1
* Bump indirect libraries dependencies

## 0.0.12
* Bump library google.golang.org/grpc to v1.82.1

## 0.0.11
* Fix release Docker builds when `go list` cannot resolve IG_VERSION (fall back to `go.mod`, fail if unset)

## 0.0.10
* Bump dependencies

## 0.0.9
* Derive Inspektor Gadget image tags and Docker base image from the `go.mod` dependency version (single source of truth)

## 0.0.8
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.54.0
* Bump indirect libraries dependencies

## 0.0.7
* Bump library google.golang.org/grpc to v1.82.0
* Bump indirect libraries dependencies

## 0.0.6
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.0.5
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.53.2
* Bump library google.golang.org/grpc to v1.81.1

## 0.0.4
* Bump library github.com/inspektor-gadget/inspektor-gadget to v0.53.1

## 0.0.3
* Bound the pending event queue with drop-oldest retention (`-max-pending-events` / `MAX_PENDING_EVENTS`, default 50000)
* Send pending events in `BatchSize` chunks instead of draining the full backlog per flush
* Rate-limited warnings when pending events are dropped during sustained backpressure

## 0.0.2
* Add DNS observability via Inspektor Gadget `trace_dns` (DNS_QUERY and DNS_RESPONSE events)

## 0.0.1
* Initial move from insights-ebpf-agent lab repo into insights-plugins as network-flow
