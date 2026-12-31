# Changelog

## 0.4.67
* Bump indirect libraries dependencies

## 0.4.66
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 0.4.65
* Bump indirect libraries dependencies

## 0.4.64
* Bump alpine to 3.25.1

## 0.4.63
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 0.4.62
* Bump dependencies

## 0.4.61
* Bump library github.com/spf13/afero to v1.16.1

## 0.4.60
* Bump indirect libraries dependencies

## 0.4.59
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 0.4.58
* Bump library github.com/fairwindsops/controller-utils to v0.4.1

## 0.4.57
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`)

## 0.4.56
* Bump library sigs.k8s.io/controller-runtime to v0.25.3
* Bump indirect libraries dependencies

## 0.4.55
* Bump dependencies

## 0.4.54
* Bump dependencies

## 0.4.53
* Bump indirect libraries dependencies

## 0.4.52
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.4.51
* Bump indirect libraries dependencies

## 0.4.50
* Bump indirect libraries dependencies

## 0.4.49
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 0.4.48
* Skip persistent-volume metadata such as `lost+found` when aggregating falco output, and keep one unreadable file from failing the report

## 0.4.47
* Bump indirect libraries dependencies

## 0.4.46
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.4.45
* Bump dependencies

## 0.4.44
* Bump indirect libraries dependencies

## 0.4.43
* Update Go module directive to 1.27.2
* Bump indirect libraries dependencies

## 0.4.42
* Bump library sigs.k8s.io/controller-runtime to v0.25.2
* Bump indirect libraries dependencies

## 0.4.41
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260928151501-3e3f5536f798
* Bump indirect libraries dependencies

## 0.4.40
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1

## 0.4.39
* Bump dependencies

## 0.4.38
* Bump library sigs.k8s.io/controller-runtime to v0.25.1

## 0.4.37
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).
* Bump google.golang.org/grpc to v1.83.2.

## 0.4.36
* Bump library github.com/sirupsen/logrus to v1.10.2
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.0
* Bump indirect libraries dependencies

## 0.4.35
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.4.34
* Bump dependencies

## 0.4.33
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 0.4.32
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 0.4.31
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260716134831-240c6416d746

## 0.4.30
* Bump dependencies

## 0.4.29
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260706151659-3762836e2f2b

## 0.4.28
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.4.27
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260622152004-92f1125b1ed1

## 0.4.26
* Bump dependencies

## 0.4.25
* Bump library k8s.io/api to v0.36.2
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2

## 0.4.24
* Bump dependencies

## 0.4.23
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260603140136-03364bc26b22

## 0.4.22
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 0.4.21
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260522154552-0eb49b80a12b
* Bump indirect libraries dependencies

## 0.4.20
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260507144355-3ec9b2d710f4
* Bump library k8s.io/api to v0.36.1
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump library sigs.k8s.io/controller-runtime to v0.24.1
* Bump indirect libraries dependencies

## 0.4.19
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260424092138-21268790da5b

## 0.4.18
* Bump library k8s.io/api to v0.36.0
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 0.4.17
* Bump library k8s.io/api to v0.35.4
* Bump library k8s.io/client-go to v0.35.4

## 0.4.16
* Bump library github.com/falcosecurity/falcosidekick to v0.0.0-20260415092148-551fba1be4c2

## 0.4.15
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 0.4.14
* Bump library k8s.io/apimachinery to v0.35.4

## 0.4.13
* Bump library k8s.io/api to version v0.35.3
* Bump library k8s.io/apimachinery to version v0.35.3
* Bump library k8s.io/client-go to version v0.35.3
* Bump indirect library dependencies

## 0.4.12
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 0.4.11
* Bump library github.com/falcosecurity/falcosidekick to version v0.0.0-20260309151552-b1f4acff5582
* Bump indirect library dependencies

## 0.4.10
* Bump library dependencies
* Bump indirect library dependencies

## 0.4.9
* Bump library dependencies
* Bump indirect library dependencies

## 0.4.8
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 0.4.7
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.8
* Bump library google.golang.org/grpc to v1.79.1
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 0.4.6
* Bump library go.opentelemetry.io/otel to v1.40.0
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 0.4.5
* Bump library github.com/falcosecurity/falcosidekick
* Bump indirect library dependencies

## 0.4.4
* Bump indirect library dependencies

## 0.4.3
* Bumped all libs

## 0.4.2
* Bump indirect libraries dependencies

## 0.4.1
* Bump library dependencies

## 0.4.0
* Bump k8s api libraries to 0.35.0

## 0.3.24
* Bump library dependencies

## 0.3.23
* Bump library dependencies

## 0.3.22
* Bumped to go 1.25.5

## 0.3.21
* Bumped go for fixing vulnerabilities

## 0.3.20
* Bumped libs

## 0.3.19
* Bumped libs version

## 0.3.18
* Bumped go to 1.24.6 for fixing vulnerability

## 0.3.17
* Fixing vulnerabilities

## 0.3.16
* Update libraries

## 0.3.15
* bumped alpine to 3.22

## 0.3.14
* Bumped libs version

## 0.3.13
* Fixing vulnerabilities

## 0.3.12
* bumped alpine to 3.21

## 0.3.11
* bumped libs

## 0.3.10
* upgraded goreleaser to v2

## 0.3.9
* add support for go workspace

## 0.3.8
* Bump alpine to 3.20

## 0.3.7
* update dependencies

## 0.3.6
* update dependencies

## 0.3.5
* update dependencies

## 0.3.4
* update dependencies

## 0.3.3
* Bump alpine to 3.19

## 0.3.2
* update dependencies

## 0.3.1
* Update to go 1.21

## 0.3.0
* avoid filename collisions
* use afero filesystem wrapper to better support unit tests
* add some unit tests for new utility functions
* allow malformed files to be skipped in Aggregate24hrsData
* remove use of deprecated io/ioutil
* standardize on usage of log library (logrus)

## 0.2.8
* update dependencies

## 0.2.7
* update alpine and x/net

## 0.2.6
* update dependencies

## 0.2.5
* update go modules

## 0.2.4
* update x/net and alpine

## 0.2.3
* Update x/text to remove CVE

## 0.2.2
* Update dependencies

## 0.2.1
* Update to go 1.19

## 0.2.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 0.1.14
* upgrade plugins on build

## 0.1.13
* Update dependencies

## 0.1.12
* update to go 1.18 and update packages

## 0.1.11
* Update alpine to remove CVE

## 0.1.10
* Bump alpine to 3.16

## 0.1.9
* update versions

## 0.1.8
* Update vulnerable packages

## 0.1.7
* Update alpine to remove CVE

## 0.1.6
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 0.1.5
* Update dependencies
## 0.1.4
* Update Go modules

## 0.1.3
* Fix panics if no podname or namespace is retrieved
## 0.1.2
* Bump alpine to 3.15

## 0.1.1
* Bump go modules

## 0.1.0
* rebuild to fix CVEs in alpine:3.14

## 0.0.1
* Initial release
