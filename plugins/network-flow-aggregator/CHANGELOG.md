# Changelog

## 0.0.48
* Bump indirect libraries dependencies

## 0.0.47
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 0.0.46
* Bump library google.golang.org/grpc to v1.86.0

## 0.0.45
* Bump alpine to 3.25.1

## 0.0.44
* Bump library google.golang.org/grpc to v1.85.1
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 0.0.43
* Bump dependencies

## 0.0.42
* Bump indirect libraries dependencies

## 0.0.41
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3

## 0.0.40
* Bump indirect libraries dependencies

## 0.0.39
* Bump dependencies

## 0.0.38
* Bump dependencies

## 0.0.37
* Bump indirect libraries dependencies

## 0.0.36
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.0.35
* Bump indirect libraries dependencies

## 0.0.34
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 0.0.33
* Bump library google.golang.org/grpc to v1.85.0
* Bump indirect libraries dependencies

## 0.0.32
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.0.31
* Bump dependencies

## 0.0.30
* Bump indirect libraries dependencies

## 0.0.29
* Update Go module directive to 1.27.2

## 0.0.28
* Bump indirect libraries dependencies

## 0.0.27
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1

## 0.0.26
* Bump library google.golang.org/grpc to v1.84.0
* Bump indirect libraries dependencies

## 0.0.25
* Bump dependencies

## 0.0.24
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 0.0.23
* Bump library google.golang.org/protobuf to v1.36.12
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump indirect libraries dependencies

## 0.0.22
* Bump library google.golang.org/grpc to v1.83.2
* Bump indirect libraries dependencies

## 0.0.21
* Bump library google.golang.org/grpc to v1.83.1
* Bump indirect libraries dependencies

## 0.0.20
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.0.19
* Bump dependencies

## 0.0.18
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.0.17
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 0.0.16
* Blank destination on server-observed TCP to avoid false service-map edges from recycled pod IPs
* Refuse pod-IP destination attribution on ephemeral ports (`>= 32768`)

## 0.0.15
* Continue Pod/Node/Loopback/LinkLocal resolution when Service or EndpointSlice lists partially fail
* Classify link-local destinations (`169.254.0.0/16`, `fe80::/10`) as `LinkLocal`/`metadata`
* Index dual-stack ClusterIPs, ExternalIPs, and LoadBalancer ingress IPs for Service matching
* Resolve unique EndpointSlice addresses to their Service on any port

## 0.0.14
* Bump library google.golang.org/grpc to v1.82.1

## 0.0.13
* Enhance network flow aggregator to support node IP resolution and improve service fallback logic.

## 0.0.12
* Enrich flow events outside the store lock so slow Kubernetes lookups cannot block upstream send
* Resolve top-controller workloads via informer listers instead of dynamic API List calls

## 0.0.11
* Add periodic upstream send progress logging, slow-send warnings, and richer connect/disconnect context

## 0.0.10
* Resolve destination identity from Pod IP (after Service lookup) and roll up to the top-controller workload, so pod-to-pod flows get workload-kind attribution

## 0.0.9
* Bump dependencies

## 0.0.8
* Enriches existing client→Service flow events with optional backend workload/pod identity using EndpointSlice pod lookup and server-side peer correlation. This enables Service→backend attribution on Insights.

## 0.0.7
* Bump library google.golang.org/grpc to v1.82.0
* Bump indirect libraries dependencies

## 0.0.6
* Add TLS support for Insights upstream gRPC client (auto-enabled on port 443)

## 0.0.5
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.0.4
* Bump library google.golang.org/grpc to v1.81.1

## 0.0.3
* Replace upstream pending queue with store send cursor so retention limits apply to unsent events
* Fix upstream flush to retain unsent events on mid-stream send failure
* Log rate-limited warnings when retention drops unsent events during backpressure

## 0.0.2
* Add DNS IP-to-hostname cache and `ExternalHostname` destination enrichment for service maps

## 0.0.1
* Initial move from insights-ebpf-agent lab repo into insights-plugins as network-flow-aggregator
