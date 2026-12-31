# Changelog

## 0.6.51
* Bump indirect libraries dependencies

## 0.6.50
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 0.6.49
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 0.6.48
* Bump dependencies

## 0.6.47
* Bump indirect libraries dependencies

## 0.6.46
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 0.6.45
* Bump library github.com/fairwindsops/controller-utils to v0.4.1

## 0.6.44
* `LOG_LEVEL=debug` sets glog verbosity to 2 when `-v`/`VERBOSE` is not set

## 0.6.43
* Bump library sigs.k8s.io/controller-runtime to v0.25.3
* Bump indirect libraries dependencies

## 0.6.42
* Bump dependencies

## 0.6.41
* Bump indirect libraries dependencies

## 0.6.40
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.6.39
* Bump indirect libraries dependencies

## 0.6.38
* Bump indirect libraries dependencies

## 0.6.37
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 0.6.36
* Bump indirect libraries dependencies

## 0.6.35
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.6.34
* Bump library github.com/prometheus/client_golang to v1.25.0
* Bump indirect libraries dependencies

## 0.6.33
* Update Go module directive to 1.27.2
* Bump indirect libraries dependencies

## 0.6.32
* Bump library sigs.k8s.io/controller-runtime to v0.25.2
* Bump indirect libraries dependencies

## 0.6.31
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1

## 0.6.30
* Bump library sigs.k8s.io/controller-runtime to v0.25.1

## 0.6.29
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.

## 0.6.28
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.0
* Bump indirect libraries dependencies

## 0.6.27
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.6.26
* Bump dependencies

## 0.6.25
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.6.24
* Bump library github.com/prometheus/client_golang to v1.24.1
* Bump indirect libraries dependencies

## 0.6.23
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 0.6.22
* Bump library github.com/prometheus/client_golang to v1.24.0
* Bump indirect libraries dependencies

## 0.6.21
* Bump dependencies

## 0.6.20
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.6.19
* Bump library k8s.io/api to v0.36.2
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2

## 0.6.18
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 0.6.17
* Bump library k8s.io/api to v0.36.1
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump library sigs.k8s.io/controller-runtime to v0.24.1
* Bump indirect libraries dependencies

## 0.6.16
* Bump library k8s.io/api to v0.36.0
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 0.6.15
* Bump library k8s.io/api to v0.35.4
* Bump library k8s.io/client-go to v0.35.4

## 0.6.14
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Release image remains `FROM scratch` (no Alpine base packages in the shipped image).

## 0.6.13
* Bump library k8s.io/apimachinery to v0.35.4

## 0.6.12
* Bump library k8s.io/api to version v0.35.3
* Bump library k8s.io/apimachinery to version v0.35.3
* Bump library k8s.io/client-go to version v0.35.3
* Bump indirect library dependencies

## 0.6.11
* Bump indirect library dependencies

## 0.6.10
* Bump library dependencies
* Bump indirect library dependencies

## 0.6.9
* Bump library dependencies
* Bump indirect library dependencies

## 0.6.8
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 0.6.7
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 0.6.6
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 0.6.5
* Bump library dependencies
* Bump indirect library dependencies

## 0.6.4
* Bump indirect library dependencies

## 0.6.3
* Bumped all libs

## 0.6.2
* Bump indirect library dependencies

## 0.6.1
* Bump library dependencies

## 0.6.0
* Bump k8s api libraries to 0.35.0

## 0.5.21
* Bump library dependencies

## 0.5.20
* Bump library dependencies

## 0.5.19
* Bumped to go 1.25.5

## 0.5.18
* Bumped go for fixing vulnerabilities

## 0.5.17
* Bumped libs

## 0.5.16
* Bumped libs version

## 0.5.15
* Bumped go to 1.24.6 for fixing vulnerability

## 0.5.14
* Fixing vulnerabilities

## 0.5.13
* Update libraries

## 0.5.12
* Bumped libs version

## 0.5.11
* Fixing vulnerabilities

## 0.5.10
* bumped libs

## 0.5.9
* upgraded go to 1.22.7

## 0.5.8
* upgraded goreleaser to v2

## 0.5.7
* add support for go workspace

## 0.5.6
* update dependencies

## 0.5.5
* update dependencies

## 0.5.4
* update dependencies

## 0.5.3
* update dependencies

## 0.5.2
* update dependencies

## 0.5.1
* Update to go 1.21

## 0.5.0
* migrate right-sizer plugin from go-funk to lo

## 0.4.9
* Update image repo for noisy-neighbor, used by E2E test workload.

## 0.4.8
* update dependencies

## 0.4.7
* update alpine and x/net

## 0.4.6
* update dependencies

## 0.4.5
* update alpine and go modules

## 0.4.4
* update go modules

## 0.4.3
* update x/net and alpine

## 0.4.2
* Update x/text to remove CVE

## 0.4.1
* Update to go 1.19

## 0.4.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 0.3.7
* Update dependencies

## 0.3.6
* update to go 1.18 and update packages

## 0.3.5
* Update alpine to remove CVE

## 0.3.4
* Update vulnerable packages

## 0.3.3
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 0.3.2
* Update dependencies
## 0.3.1
* Fix panic when attempting to log pod termination time from an incorrect pod-spec field (FWI-1313).
* Failure to fetch an OOM-killed pod because of a `NotFound` error is no longer logged as an error.

## 0.3.0
* Add option to filter the Kubernetes namespaces where memory limits will be updated.

## 0.2.4
* Add updating memory limits to the end-to-end test.

## 0.2.3
* Update Go modules

## 0.2.2
* Add end-to-end tests for right-sizer controller.

## 0.2.1

* Fix detecting the first OOM-kill of a pod.

## 0.2.0

* Add an option to update memory limits of the pod-controller (Deployment) in response to OOM-killed pods, using a configurable increment and maximum.
* Add a global `--namespace` flag to limit Kubernetes namespaces considered for both creating action-items and updating memory limits.
* Add an HTTP health-check endpoint, for Kubernetes readiness and liveness probes.

## 0.1.0

* Initial release

