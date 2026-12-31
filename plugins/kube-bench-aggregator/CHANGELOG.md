# Changelog

## 0.4.50
* Bump indirect libraries dependencies

## 0.4.49
* Bump indirect libraries dependencies

## 0.4.48
* Bump alpine to 3.25.1

## 0.4.47
* Bump indirect libraries dependencies

## 0.4.46
* Bump dependencies

## 0.4.45
* Bump indirect libraries dependencies

## 0.4.44
* Bump indirect libraries dependencies

## 0.4.43
* Bump indirect libraries dependencies

## 0.4.42
* Bump indirect libraries dependencies

## 0.4.41
* Bump indirect libraries dependencies

## 0.4.40
* Bump dependencies

## 0.4.39
* Bump dependencies

## 0.4.38
* Bump indirect libraries dependencies

## 0.4.37
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.4.36
* Bump indirect libraries dependencies

## 0.4.35
* Bump indirect libraries dependencies

## 0.4.34
* Bump indirect libraries dependencies

## 0.4.33
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.4.32
* Bump dependencies

## 0.4.31
* Bump indirect libraries dependencies

## 0.4.30
* Update Go module directive to 1.27.2

## 0.4.29
* Bump indirect libraries dependencies

## 0.4.28
* Bump dependencies

## 0.4.27
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 0.4.26
* Bump indirect libraries dependencies

## 0.4.25
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.4.24
* Bump dependencies

## 0.4.23
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.4.22
* Bump dependencies

## 0.4.21
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.4.20
* Bump dependencies

## 0.4.19
* Bump dependencies

## 0.4.18
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 0.4.17
* Bump dependencies

## 0.4.16
* Bump dependencies

## 0.4.15
* Bump dependencies

## 0.4.14
* Bump dependencies

## 0.4.13
* Bump dependencies

## 0.4.12
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 0.4.11
* Bump indirect library dependencies

## 0.4.10
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 0.4.9
* Bump indirect library dependencies

## 0.4.8
* Bump library dependencies
* Bump indirect library dependencies

## 0.4.6
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 0.4.5
* Bump library k8s.io/client-go to v0.35.1
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 0.4.4
* Bump library golang.org/x/sys to v0.41.0
* Bump indirect library dependencies

## 0.4.3
* Bump indirect library dependencies

## 0.4.2
* Bumped all libs

## 0.4.1
* Bump indirect library dependencies

## 0.4.0
* Bump k8s api libraries to 0.35.0

## 0.3.37
* Bump library dependencies

## 0.3.36
* Bump library dependencies

## 0.3.35
* Bumped to go 1.25.5

## 0.3.34
* Bumped go for fixing vulnerabilities

## 0.3.33
* Bumped libs

## 0.3.32
* Bumped libs version

## 0.3.31
* Bumped kube-bench

## 0.3.30
* Bumped go to 1.24.6 for fixing vulnerability

## 0.3.29
* Fixing vulnerabilities

## 0.3.28
* Update libraries

## 0.3.27
* bumped alpine to 3.22

## 0.3.26
* Added output temp file

## 0.3.25
* Bumped kube-bench lib

## 0.3.24
* Bumped libs version

## 0.3.23
* Fixing vulnerabilities

## 0.3.22
* bumped alpine to 3.21

## 0.3.21
* bumped libs

## 0.3.20
* Bumped kube-bench to v0.9.1

## 0.3.19
* Bumped kube-bench version

## 0.3.18
* upgraded goreleaser to v2

## 0.3.17
* add support for go workspace

## 0.3.16
* Bump alpine to 3.20

## 0.3.15
* update dependencies

## 0.3.14
* update dependencies

## 0.3.13
* update dependencies

## 0.3.12
* Bump alpine to 3.19

## 0.3.11
* update dependencies

## 0.3.10
* Update to go 1.21

## 0.3.9
* update dependencies

## 0.3.8
* update alpine and x/net

## 0.3.7
* update dependencies

## 0.3.6
* update alpine and go modules

## 0.3.5
* update go modules

## 0.3.4
* update x/net and alpine

## 0.3.3
* Update kube-bench to 0.6.10

## 0.3.2
* Update x/text to remove CVE

## 0.3.1
* Update to go 1.19

## 0.3.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 0.2.20
* Update dependencies

## 0.2.19
* update packages

## 0.2.18
* update to go 1.18 and update packages

## 0.2.17
* Update alpine to remove CVE

## 0.2.16
* Bump alpine to 3.16

## 0.2.15
* update versions

## 0.2.14
* update versions

## 0.2.13
* Update kube-bench to 0.6.7
## 0.2.12
* Update vulnerable packages

## 0.2.11
* Update alpine to remove CVE

## 0.2.10
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 0.2.9
* Update dependencies
## 0.2.8
* Bump alpine to 3.15

## 0.2.7
* Bump go modules

## 0.2.6
* rebuild to fix CVEs in alpine:3.14

## 0.2.5
* Bump dependencies and rebuild

## 0.2.4
* rebuild to fix CVEs in alpine:3.14

## 0.2.3
* rebuilt to fix CVEs in alpine 3.14

## 0.2.2
* update Go modules

## 0.2.1
* Update Go and modules

## 0.2.0
* update go dependencies

## 0.1.3
* Bump kube-bench to 0.6.3

## 0.1.2
* Bump Alpine to 3.14
## 0.1.1
* Update alpine image

## 0.1.0
* Initial release
