# Changelog

## 1.9.50
* Bump library github.com/prometheus/common to v0.75.0
* Bump indirect libraries dependencies

## 1.9.49
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 1.9.48
* Bump indirect libraries dependencies

## 1.9.47
* Bump alpine to 3.25.1

## 1.9.46
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 1.9.45
* Bump dependencies

## 1.9.44
* Bump indirect libraries dependencies

## 1.9.43
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 1.9.42
* Bump library github.com/fairwindsops/controller-utils to v0.4.1

## 1.9.41
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`). `LOGRUS_LEVEL` is still honored when `LOG_LEVEL` is unset

## 1.9.40
* Bump library github.com/prometheus/common to v0.74.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.3
* Bump indirect libraries dependencies

## 1.9.39
* Bump dependencies

## 1.9.38
* Bump dependencies

## 1.9.37
* Bump library golang.org/x/oauth2 to v0.38.0

## 1.9.36
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 1.9.35
* Bump indirect libraries dependencies

## 1.9.34
* Bump library github.com/prometheus/common to v0.73.1
* Bump indirect libraries dependencies

## 1.9.33
* Bump library github.com/prometheus/common to v0.73.0
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 1.9.32
* Bump indirect libraries dependencies

## 1.9.31
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 1.9.30
* Bump dependencies

## 1.9.29
* Bump library github.com/prometheus/client_golang to v1.25.0
* Bump library github.com/prometheus/common to v0.72.1
* Bump indirect libraries dependencies

## 1.9.28
* Update Go module directive to 1.27.2
* Bump indirect libraries dependencies

## 1.9.27
* Bump library sigs.k8s.io/controller-runtime to v0.25.2
* Bump indirect libraries dependencies

## 1.9.26
* Bump library github.com/prometheus/common to v0.72.0
* Bump indirect libraries dependencies

## 1.9.25
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1

## 1.9.24
* Bump dependencies

## 1.9.23
* Bump library sigs.k8s.io/controller-runtime to v0.25.1

## 1.9.22
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 1.9.21
* Bump library github.com/prometheus/common to v0.71.0
* Bump library github.com/sirupsen/logrus to v1.10.2
* Bump library github.com/stretchr/testify to v1.12.1
* Bump library golang.org/x/oauth2 to v0.37.0
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.0
* Bump indirect libraries dependencies

## 1.9.20
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 1.9.19
* Bump dependencies

## 1.9.18
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 1.9.17
* Bump library github.com/prometheus/client_golang to v1.24.1

## 1.9.16
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 1.9.15
* Bump library github.com/prometheus/common to v0.70.1
* Bump indirect libraries dependencies

## 1.9.14
* Bump library github.com/prometheus/client_golang to v1.24.0
* Bump indirect libraries dependencies

## 1.9.13
* Bump library github.com/prometheus/common to v0.70.0
* Bump indirect libraries dependencies

## 1.9.12
* Bump dependencies

## 1.9.11
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 1.9.10
* Bump library github.com/prometheus/common to v0.69.0

## 1.9.9
* Bump dependencies

## 1.9.8
* Bump library k8s.io/api to v0.36.2
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2

## 1.9.7
* Bump dependencies

## 1.9.6
* Bump library github.com/prometheus/common to v0.68.1

## 1.9.5
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 1.9.4
* Bump library github.com/prometheus/common to v0.68.0

## 1.9.3
* Bump library k8s.io/api to v0.36.1
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump library sigs.k8s.io/controller-runtime to v0.24.1
* Bump indirect libraries dependencies

## 1.9.2
* Bump library k8s.io/api to v0.36.0
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 1.9.1
* Bump library k8s.io/api to v0.35.4
* Bump library k8s.io/client-go to v0.35.4

## 1.9.0
* Adjusting prometheus collector for in-place pod resize

## 1.8.18
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 1.8.17
* Bump library k8s.io/apimachinery to v0.35.4

## 1.8.16
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.3

## 1.8.15
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 1.8.14
* Improved collecting GPU usage

## 1.8.13
* Bump indirect library dependencies

## 1.8.12
* Bump library dependencies
* Bump indirect library dependencies

## 1.8.11
* GKE Managed Prometheus fallback for kube-state-metrics request/limit metrics when KSM returns no data

## 1.8.10
* Bump library dependencies
* Bump indirect library dependencies

## 1.8.9
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 1.8.8
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 1.8.7
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 1.8.6
* Bump library github.com/golang-jwt/jwt/v5 to v5.3.1
* Bump indirect library dependencies

## 1.8.5
* Collecting GPU limits/requests even without usage metrics

## 1.8.4
* Bump indirect library dependencies

## 1.8.3
* Bumped all libs

## 1.8.2
* Fix AMD GPU utilization metric name to use `GPU_GFX_ACTIVITY` from AMD Device Metrics Exporter (ROCm)

## 1.8.1
* Bump github.com/prometheus/common to v0.67.5

## 1.8.0
* Support to collect GPU metrics

## 1.7.0
* Add Grafana Mimir and multi-tenant Prometheus backend support via `X-Scope-OrgID` header
* Add `PROMETHEUS_TENANT_ID` environment variable for tenant configuration
* Add `PROMETHEUS_BEARER_TOKEN` environment variable for explicit token authentication
* Introduce functional options pattern (`GetClientWithOptions`) for extensible client configuration

## 1.6.1
* Bump library dependencies

## 1.6.0
* Bump k8s api libraries to 0.35.0

## 1.5.21
* Bump library dependencies

## 1.5.20
* Bump library dependencies

## 1.5.19
* Bumped to go 1.25.5

## 1.5.18
* Bumped go for fixing vulnerabilities

## 1.5.17
* Bumped libs

## 1.5.16
* Bumped libs version

## 1.5.15
* Bumped go to 1.24.6 for fixing vulnerability

## 1.5.14
* Fixing vulnerabilities

## 1.5.13
* Update libraries

## 1.5.12
* bumped alpine to 3.22

## 1.5.11
* Fixed CPU bug on millicores

## 1.5.10
* Making sure only files are updaloded only when they are ready to

## 1.5.9
* Making kube state metrics non zero validation off by default

## 1.5.8
* Bumped libs version

## 1.5.7
* Fixing vulnerabilities

## 1.5.6
* bumped alpine to 3.21

## 1.5.5
* bumped libs

## 1.5.4
* upgraded prometheus lib

## 1.5.3
* upgraded go to 1.22.7

## 1.5.2
* upgraded goreleaser to v2

## 1.5.1
* add support for go workspace

## 1.5.0
* added all-zero validation for ksm and cAdvisor

## 1.4.8
* Bump alpine to 3.20

## 1.4.7
* round prometheus metrics to 1 milli CPU

## 1.4.6
* added overhead costs to prometheus plugin

## 1.4.5
* google managed prometheus cluster filter

## 1.4.4
* Added google access token to prometheus plugin

## 1.4.3
* update dependencies

## 1.4.2
* update dependencies

## 1.4.1
* update dependencies

## 1.4.0
* Added CPU and Memory idle data

## 1.3.8
* update dependencies

## 1.3.7
* Bump alpine to 3.19

## 1.3.6
* update dependencies

## 1.3.5
* Update to go 1.21

## 1.3.4
* Prometheus bug fix

## 1.3.3
* storage metric bug fix

## 1.3.2
* fixing network transmit and receive

## 1.3.1
* update dependencies

## 1.3.0
* Add storage capacity to the metrics submitted to Insights.

## 1.2.0
* Add network transmit bytes, and network received bytes, to the metrics submitted to Insights.
* Add ability to output debug logs using the `LOGRUS_LEVEL` environment variable.

## 1.1.9
* update alpine and x/net

## 1.1.8
* update dependencies

## 1.1.7
* update alpine and go modules

## 1.1.6
* update go modules

## 1.1.5
* update x/net and alpine

## 1.1.4
* Update x/text to remove CVE

## 1.1.3
* update controller-utils to 0.3.0

## 1.1.2
* Update to go 1.19

## 1.1.1
* improve pod owner matching

## 1.1.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 1.0.7
* upgrade plugins on build

## 1.0.6
* Update dependencies

## 1.0.5
* update to go 1.18 and update packages

## 1.0.4
* Update alpine to remove CVE

## 1.0.3
* Bump alpine to 3.16

## 1.0.2
* update versions

## 1.0.1
* Update vulnerable packages

## 1.0.0
* rename output file from `resource-metrics.json` to `prometheus-metrics.json`

## 0.4.15
* Update alpine to remove CVE

## 0.4.14
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 0.4.13
* Update dependencies

## 0.4.12
* Update Go modules

## 0.4.11
* Bump alpine to 3.15
## 0.4.10
* Bump go modules

## 0.4.9
* rebuild to fix CVEs in alpine:3.14

## 0.4.8
* Stop skipping data for non-/kubepod prefixes

## 0.4.7
* Bump dependencies and rebuild

## 0.4.6
* Added Request and Limit values
* Modify resource id format to cater for new prometheus and kubernetes versions(v1.21.1)

## 0.4.5
* Add some logs

## 0.4.4
* rebuild to fix CVEs in alpine:3.14

## 0.4.3
* rebuilt to fix CVEs in alpine 3.14

## 0.4.2
* update Go modules

## 0.4.1
* Update Go and modules

## 0.4.0
* update go dependencies

## 0.3.3
* Bump Alpine to 3.14

## 0.3.2

* Only retrieve 1.5x data instead of 2x data.

## 0.3.1

* Update alpine image

## 0.3.0

* Change the model of the output into an object

## 0.2.0

* Changed the path of the output file

## 0.1.0

* Initial release
