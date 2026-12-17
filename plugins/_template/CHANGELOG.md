# Changelog

## 0.1.42
* Bump alpine to 3.25.1

## 0.1.41
* Build with Go 1.27.5 via `GOTOOLCHAIN=go1.27.5` in release builds.

## 0.1.40
* Build with Go 1.27.4 via `GOTOOLCHAIN=go1.27.4` in release builds.

## 0.1.39
* Update alpine Docker tag to v3.24.4

## 0.1.38
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 0.1.37
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via `GOTOOLCHAIN=go1.27.3` in release builds.

## 0.1.36
* Update alpine Docker tag to v3.24.3

## 0.1.35
* Build with Go 1.27.2 via `GOTOOLCHAIN=go1.27.2` in release builds.

## 0.1.34
* Bumped versions

## 0.1.33
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.

## 0.1.32
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 0.1.31
* Build with Go 1.26.6 via module `go` version and `GOTOOLCHAIN=go1.26.6` in release builds.

## 0.1.30
* Document that CI scan / Insights image lists prefer GAR and pin semver

## 0.1.29
* Dual-push images to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`) alongside Quay. GAR uses immutable tags only (commit SHA + semver); floating tags stay Quay-only.

## 0.1.28
* Build with Go 1.26.5 via module `go` version and `GOTOOLCHAIN=go1.26.5` in release builds.

## 0.1.27
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 0.1.26
* Bump dependencies

## 0.1.25
* Pin runtime image to Alpine 3.24.0.

## 0.1.24
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 0.1.23
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 0.1.22
* revert apt upgrade

## 0.1.21
* apt upgrade

## 0.1.20
* bumped alpine to 3.23

## 0.1.19
* bumped alpine to 3.22

## 0.1.18
* bumped alpine to 3.21

## 0.1.17
* upgraded goreleaser

## 0.1.16
* remove redundant GO11MODULE

## 0.1.15
* Bump alpine to 3.20

## 0.1.14
* Bump alpine to 3.19

## 0.1.13
* Update alpine

## 0.1.12
* update alpine and x/net

## 0.1.11
* update dependencies

## 0.1.10
* update x/net and alpine
## 0.1.9
* Add sample goreleaser config and Dockerfile

## 0.1.8
* Update dependencies

## 0.1.7
* Update alpine to remove CVE

## 0.1.3
* rebuild to fix CVEs in alpine:3.14
## 0.1.2
* rebuild to fix CVEs in alpine:3.14

## 0.1.1
* rebuilt to fix CVEs in alpine 3.14

## 0.1.0

* Initial release

