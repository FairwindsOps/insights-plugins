# Changelog

## 1.4.55
* Bump indirect libraries dependencies

## 1.4.54
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 1.4.53
* Bump alpine to 3.25.1

## 1.4.52
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 1.4.51
* Bump dependencies

## 1.4.50
* Bump indirect libraries dependencies

## 1.4.49
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 1.4.48
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`)

## 1.4.47
* Bump library sigs.k8s.io/controller-runtime to v0.25.3
* Bump indirect libraries dependencies

## 1.4.46
* Bump dependencies

## 1.4.45
* Bump dependencies

## 1.4.44
* Bump indirect libraries dependencies

## 1.4.43
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 1.4.42
* Bump indirect libraries dependencies

## 1.4.41
* Bump indirect libraries dependencies

## 1.4.40
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 1.4.39
* Bump indirect libraries dependencies

## 1.4.38
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 1.4.37
* Bump dependencies

## 1.4.36
* Bump indirect libraries dependencies

## 1.4.35
* Update Go module directive to 1.27.2
* Bump indirect libraries dependencies

## 1.4.34
* Bump library sigs.k8s.io/controller-runtime to v0.25.2
* Bump indirect libraries dependencies

## 1.4.33
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1

## 1.4.32
* Bump dependencies

## 1.4.31
* Bump library sigs.k8s.io/controller-runtime to v0.25.1

## 1.4.30
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 1.4.29
* Bump library github.com/sirupsen/logrus to v1.10.2
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.0
* Bump indirect libraries dependencies

## 1.4.28
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 1.4.27
* Bump dependencies

## 1.4.26
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 1.4.25
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 1.4.24
* Bump dependencies

## 1.4.23
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 1.4.22
* Bump dependencies

## 1.4.21
* Bump library k8s.io/api to v0.36.2
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2

## 1.4.20
* Bump dependencies

## 1.4.19
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 1.4.18
* Bump library k8s.io/api to v0.36.1
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump library sigs.k8s.io/controller-runtime to v0.24.1
* Bump indirect libraries dependencies

## 1.4.17
* Bump library k8s.io/api to v0.36.0
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 1.4.16
* Bump library k8s.io/api to v0.35.4
* Bump library k8s.io/client-go to v0.35.4

## 1.4.15
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 1.4.14
* Bump library k8s.io/apimachinery to v0.35.4

## 1.4.13
* Bump library k8s.io/api to version v0.35.3
* Bump library k8s.io/apimachinery to version v0.35.3
* Bump library k8s.io/client-go to version v0.35.3
* Bump indirect library dependencies

## 1.4.12
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 1.4.11
* Bump indirect library dependencies

## 1.4.10
* Bump library dependencies
* Bump indirect library dependencies

## 1.4.9
* Bump library dependencies
* Bump indirect library dependencies

## 1.4.8
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 1.4.7
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 1.4.6
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 1.4.5
* Bump library dependencies
* Bump indirect library dependencies

## 1.4.4
* Bump indirect library dependencies

## 1.4.3
* Bumped all libs

## 1.4.2
* Bump indirect library dependencies

## 1.4.1
* Bump library dependencies

## 1.4.0
* Bump k8s api libraries to 0.35.0

## 1.3.35
* Bump library dependencies

## 1.3.34
* Bump library dependencies

## 1.3.33
* Bumped to go 1.25.5

## 1.3.32
* Bumped go for fixing vulnerabilities

## 1.3.31
* Bumped libs

## 1.3.30
* Bumped libs version

## 1.3.29
* Bumped go to 1.24.6 for fixing vulnerability

## 1.3.28
* Fixing vulnerabilities

## 1.3.27
* Update libraries

## 1.3.26
* bumped alpine to 3.22

## 1.3.25
* Added output temp file

## 1.3.24
* Bumped libs version

## 1.3.23
* Fixing vulnerabilities

## 1.3.22
* bumped alpine to 3.21

## 1.3.21
* bumped libs

## 1.3.20
* upgraded go to 1.22.7

## 1.3.19
* upgraded goreleaser to v2

## 1.3.18
* add support for go workspace

## 1.3.17
* Bump alpine to 3.20

## 1.3.16
* update dependencies

## 1.3.15
* update dependencies

## 1.3.14
* update dependencies

## 1.3.13
* update dependencies

## 1.3.12
* Bump alpine to 3.19

## 1.3.11
* update dependencies

## 1.3.10
* Update to go 1.21

## 1.3.9
* update dependencies

## 1.3.8
* updated rbac schema
## 1.3.7
* update alpine and x/net

## 1.3.6
* update dependencies

## 1.3.5
* update alpine and go modules

## 1.3.4
* update go modules

## 1.3.3
* update x/net and alpine

## 1.3.2
* Update x/text to remove CVE

## 1.3.1
* Update to go 1.19

## 1.3.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 1.2.19
* upgrade plugins on build

## 1.2.18
* Update dependencies

## 1.2.17
* update to go 1.18 and update packages

## 1.2.16
* Update alpine to remove CVE

## 1.2.15
* Bump alpine to 3.16

## 1.2.14
* update versions

## 1.2.13
* Update vulnerable packages

## 1.2.12
* Update alpine to remove CVE

## 1.2.11
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 1.2.10
* Update dependencies
## 1.2.9
* Update Go modules

## 1.2.8
* Bump alpine to 3.15

## 1.2.7
* Bump go modules

## 1.2.6
* rebuild to fix CVEs in alpine:3.14

## 1.2.5
* Bump dependencies and rebuild

## 1.2.4
* rebuild to fix CVEs in alpine:3.14

## 1.2.3
* rebuilt to fix CVEs in alpine 3.14

## 1.2.2
* update Go modules

## 1.2.1
* Update Go and modules

## 1.2.0
* update go dependencies

## 1.1.2
* Bump Alpine to 3.14

## 1.1.1
* Update alpine image

## 1.1.0
* Increased version of kube API

## 1.0.0
* Initial release
