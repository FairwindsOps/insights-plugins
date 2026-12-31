# Changelog

## 3.1.65
* Bump indirect libraries dependencies

## 3.1.64
* Bump library github.com/open-policy-agent/opa to v1.23.3
* Bump library k8s.io/api to v0.38.0
* Bump library k8s.io/apimachinery to v0.38.0
* Bump library k8s.io/client-go to v0.38.0
* Bump indirect libraries dependencies

## 3.1.63
* Bump alpine to 3.25.1

## 3.1.62
* Bump library github.com/open-policy-agent/opa to v1.23.2
* Bump library k8s.io/api to v0.37.4
* Bump library k8s.io/apimachinery to v0.37.4
* Bump library k8s.io/client-go to v0.37.4
* Bump indirect libraries dependencies

## 3.1.61
* Bump dependencies

## 3.1.60
* Bump indirect libraries dependencies

## 3.1.59
* Bump library github.com/open-policy-agent/opa to v1.23.0
* Bump indirect libraries dependencies

## 3.1.58
* Bump library k8s.io/api to v0.37.3
* Bump library k8s.io/apimachinery to v0.37.3
* Bump library k8s.io/client-go to v0.37.3
* Bump indirect libraries dependencies

## 3.1.57
* Add `LOG_LEVEL` environment variable to set the log level (`debug`, `info`, `warn`, `error`; default `info`). `--debug` still forces `debug`

## 3.1.56
* Bump library github.com/open-policy-agent/opa to v1.22.4
* Bump library sigs.k8s.io/controller-runtime to v0.25.3
* Bump indirect libraries dependencies

## 3.1.55
* Bump dependencies

## 3.1.54
* Bump dependencies

## 3.1.53
* Bump library github.com/open-policy-agent/opa to v1.22.2
* Bump indirect libraries dependencies

## 3.1.52
* Skip already-published GAR commit and architecture tags on release reruns, since those tags are immutable

## 3.1.51
* Bump indirect libraries dependencies

## 3.1.50
* Bump library github.com/open-policy-agent/opa to v1.22.0
* Bump indirect libraries dependencies

## 3.1.49
* Bump library k8s.io/api to v0.37.2
* Bump library k8s.io/apimachinery to v0.37.2
* Bump library k8s.io/client-go to v0.37.2
* Bump indirect libraries dependencies

## 3.1.48
* Bump library github.com/open-policy-agent/opa to v1.21.4
* Bump indirect libraries dependencies

## 3.1.47
* Build with Go 1.27.3 (stdlib CVE-2026-111943) via module `go` version and `GOTOOLCHAIN=go1.27.3` in release builds.

## 3.1.46
* Bump dependencies

## 3.1.45
* Bump indirect libraries dependencies

## 3.1.44
* Update Go module directive to 1.27.2
* Bump indirect libraries dependencies

## 3.1.43
* Bump library sigs.k8s.io/controller-runtime to v0.25.2
* Bump indirect libraries dependencies

## 3.1.42
* Bump library github.com/open-policy-agent/opa to v1.21.1

## 3.1.41
* Bump library github.com/open-policy-agent/opa to v1.21.0
* Bump library k8s.io/api to v0.37.1
* Bump library k8s.io/apimachinery to v0.37.1
* Bump library k8s.io/client-go to v0.37.1
* Bump indirect libraries dependencies

## 3.1.40
* Bump dependencies

## 3.1.39
* Bump library sigs.k8s.io/controller-runtime to v0.25.1

## 3.1.38
* Build with Go 1.27.1 via module `go` version and `GOTOOLCHAIN=go1.27.1` in release builds.
* Rebuild Alpine runtime image to pick up libssl3/libcrypto3 3.5.8-r0 (CVE-2026-63072, CVE-2026-63073, CVE-2026-63074, CVE-2026-63075, CVE-2026-63076, CVE-2026-14456, CVE-2026-14457, CVE-2026-18798, CVE-2026-54874, CVE-2026-75803).

## 3.1.37
* Bump library github.com/open-policy-agent/opa to v1.20.2
* Bump library github.com/sirupsen/logrus to v1.10.2
* Bump library github.com/stretchr/testify to v1.12.1
* Bump library k8s.io/api to v0.37.0
* Bump library k8s.io/apimachinery to v0.37.0
* Bump library k8s.io/client-go to v0.37.0
* Bump library sigs.k8s.io/controller-runtime to v0.25.0
* Bump indirect libraries dependencies

## 3.1.36
* Only push the GAR version tag when it has not been published, since GAR tags are immutable

## 3.1.35
* Bump dependencies

## 3.1.34
* Also publish image to Google Artifact Registry (`us-docker.pkg.dev/fairwinds-ops/oss`)

## 3.1.33
* Bump library k8s.io/api to v0.36.3
* Bump library k8s.io/apimachinery to v0.36.3
* Bump library k8s.io/client-go to v0.36.3
* Bump indirect libraries dependencies

## 3.1.32
* Bump dependencies

## 3.1.31
* Bump library github.com/open-policy-agent/opa to v1.18.2

## 3.1.30
* Bump library github.com/open-policy-agent/opa to v1.18.1

## 3.1.29
* Bump library github.com/open-policy-agent/opa to v1.18.0
* Bump indirect libraries dependencies

## 3.1.28
* Build with Go 1.26.4 (stdlib CVE-2026-42504, CVE-2026-42507, CVE-2026-27145) via module `go` version and `GOTOOLCHAIN=go1.26.4` in release builds.

## 3.1.27
* Bump dependencies

## 3.1.26
* Bump library k8s.io/api to v0.36.2
* Bump library k8s.io/apimachinery to v0.36.2
* Bump library k8s.io/client-go to v0.36.2

## 3.1.25
* Bump dependencies

## 3.1.24
* Bump library github.com/open-policy-agent/opa to v1.17.1

## 3.1.23
* Build with Go 1.26.3 (stdlib CVE-2026-42501, CVE-2026-39825, CVE-2026-39826, CVE-2026-39823) via module `go` version and `GOTOOLCHAIN=go1.26.3` in release builds.

## 3.1.22
* Bump library github.com/open-policy-agent/opa to v1.17.0
* Bump indirect libraries dependencies

## 3.1.21
* Bump library github.com/open-policy-agent/opa to v1.16.2
* Bump library k8s.io/api to v0.36.1
* Bump library k8s.io/apimachinery to v0.36.1
* Bump library k8s.io/client-go to v0.36.1
* Bump library sigs.k8s.io/controller-runtime to v0.24.1
* Bump indirect libraries dependencies

## 3.1.20
* Bump library k8s.io/api to v0.36.0
* Bump library k8s.io/apimachinery to v0.36.0
* Bump library k8s.io/client-go to v0.36.0
* Bump indirect libraries dependencies

## 3.1.19
* Bump library k8s.io/api to v0.35.4
* Bump library k8s.io/client-go to v0.35.4

## 3.1.18
* Build with Go 1.26.2 (stdlib CVE-2026-32280, CVE-2026-32281, CVE-2026-32283, CVE-2026-33810) via module `go` version and `GOTOOLCHAIN=go1.26.2` in release builds.
* Pin runtime image to Alpine 3.23.4 (addresses Alpine OpenSSL CVE-2026-28390 and musl CVE-2026-40200 where applicable).

## 3.1.17
* Bump library k8s.io/apimachinery to v0.35.4

## 3.1.16
* Bump library github.com/open-policy-agent/opa to v1.15.2
* Bump indirect library dependencies

## 3.1.15
* Bump library github.com/open-policy-agent/opa to v1.15.1
* Bump indirect library dependencies

## 3.1.14
* Bump library k8s.io/api to version v0.35.3
* Bump library k8s.io/apimachinery to version v0.35.3
* Bump library k8s.io/client-go to version v0.35.3
* Bump indirect library dependencies

## 3.1.13
* Harden Alpine-based Docker images: targeted upgrades for libcrypto3, libssl3, and zlib instead of full `apk upgrade` (narrower supply-chain exposure).

## 3.1.12
* Bump indirect library dependencies

## 3.1.11
* Bump library dependencies
* Bump indirect library dependencies

## 3.1.10
* Bump library dependencies
* Bump indirect library dependencies

## 3.1.9
* Bumped to Go 1.26
* Bump library dependencies
* Bump indirect library dependencies

## 3.1.8
* Bump library k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.35.1
* Bump library golang.org/x/crypto to v0.48.0
* Bump library golang.org/x/net to v0.50.0
* Bump library golang.org/x/term to v0.40.0
* Bump library golang.org/x/text to v0.34.0
* Bump indirect library dependencies

## 3.1.7
* Bump library github.com/lestrrat-go/httprc/v3 to v3.0.4
* Bump library go.opentelemetry.io/otel to v1.40.0
* Bump library golang.org/x/oauth2 to v0.35.0
* Bump library golang.org/x/sys to v0.41.0
* Bump library sigs.k8s.io/structured-merge-diff/v6 to v6.3.2
* Bump indirect library dependencies

## 3.1.6
* Bump library github.com/open-policy-agent/opa to v1.13.1
* Bump indirect library dependencies

## 3.1.5
* Bug fix on collecting results from libs

## 3.1.4
* Bump indirect library dependencies

## 3.1.3
* Bumped all libs

## 3.1.2
* Bump github.com/open-policy-agent/opa to v1.12.2

## 3.1.1
* Bump library dependencies

## 3.1.0
* Bump k8s api libraries to 0.35.0

## 3.0.7
* Bump library dependencies

## 3.0.6
* Bump library dependencies

## 3.0.5
* Bumped to go 1.25.5

## 3.0.4
* Bumped go for fixing vulnerabilities

## 3.0.3
* Bumped libs

## 3.0.2
* Bumped libs version

## 3.0.1
* Bumped go to 1.24.6 for fixing vulnerability

## 3.0.0
* Remove support to OPA V1

## 2.6.9
* Bumped libs versions

## 2.6.8
* Fixing vulnerabilities

## 2.6.7
* Update libraries

## 2.6.6
* bumped alpine to 3.22

## 2.6.5
* Fixed OPA vulnerabilities

## 2.6.4
* Added output temp file

## 2.6.3
* duplicating Rego example for V1

## 2.6.2
* Support to OPA libs V0 and V1

## 2.6.1
* Added parameter to retrieve rego v1 checks

## 2.6.0
* Support to OPA v0 and v1

## 2.5.9
* Reverted OPA to 0.70.0

## 2.5.8
* Bumped libs version

## 2.5.7
* Fixing vulnerabilities

## 2.5.6
* OPA v1 deprecation message

## 2.5.5
* bumped alpine to 3.21

## 2.5.4
* multiple rules values in OPA

## 2.5.3
* bumped libs

## 2.5.2
* upgraded go to 1.22.7

## 2.5.1
* upgraded goreleaser to v2

## 2.5.0
* Add support for OPA Custom libs

## 2.4.8
* add support for go workspace

## 2.4.7
* Bump alpine to 3.20

## 2.4.6
* update dependencies

## 2.4.5
* update dependencies

## 2.4.4
* update dependencies

## 2.4.3
* update dependencies

## 2.4.2
* Adding an OPA policy to detect GKE clusterrolebinding/rolebindings with disallowed default principals

## 2.4.1
* Bump alpine to 3.19

## 2.4.0
* add checks for nginx cves 4886, 5054, and 5043

## 2.3.2
* update dependencies

## 2.3.1
* Update to go 1.21


## 2.3.0
* migrate opa plugin from go-funk to lo

## 2.2.8
* update dependencies

## 2.2.7
* update alpine and x/net

## 2.2.6
* update dependencies

## 2.2.5
* update alpine and go modules
## 2.2.4
* Add an ingress host conlict example in v2

## 2.2.3
* update go modules

## 2.2.2
* update x/net and alpine

## 2.2.1
* Add docker-socket check opa policy template.

## 2.2.0
* Add support for `insightsinfo("admissionRequest")` that exposes the admission request

## 2.1.2
* Update x/text to remove CVE

## 2.1.1
* Update to go 1.19

## 2.1.0
* Build docker images for linux/arm64, and update to Go 1.19.1

## 2.0.18
* upgrade plugins on build

## 2.0.17
* Update dependencies

## 2.0.16
* support HPA v2beta1 for local files

## 2.0.15
* update to go 1.18 and update packages

## 2.0.14
* Update alpine to remove CVE

## 2.0.13
* Validate modified OPA policies in CI.

## 2.0.12
* update versions

## 2.0.11
* Bump alpine to 3.16

## 2.0.10
* update versions

## 2.0.9
* Update vulnerable packages

## 2.0.8
* Update vulnerable packages

## 2.0.7
* Update alpine to remove CVE

## 2.0.6
* Add a `version` package to reflect the plugin version in reports.

## 2.0.4
* Add V2 varients of example CustomCheck policies.

## 2.0.3
* Fix checks always logging an error indicating "0 errors occurred."

## 2.0.2
* Adding an OPA policy to catch DNS hostnames longer than 63 characters.

## 2.0.1
* Fix go.mod `module`, and `import`s, to use plugins sub-directory.

## 2.0.0

* Processing of checks is no longer interrupted by a failure to list objects for one of the checks Kube targets. The remaining targets will be checked, and errors reflected in the plugin log.
  * Only 3 errors are logged per check, to avoid overwhelming logs. Enable OPA plugin debug logging to log errors involving all objects.
* Process v2 CustomChecks, which use a list of Kubernetes APIGroup/Kind passed to the OPA plugin, instead of Insights Instance yaml accompanying the rego policy.
* Add command-line options to specify Kubernetes resource targets for V2 custom checks, and to enable debug logging.
* Use the CustomCheck name as the `EventType`, instead of the Check Instance name.

## 1.0.2
* Errors from the `kubernetes` function now cause rego to fail, and log warnings.
* Errors processing OPA policies are no longer logged multiple times, and are bundled and returned at the end of the plugin run.
* Add a `insightsinfo` function that makes Insights information available in policies.

## 1.0.1
* Update dependencies
## 1.0.0
* Remove Opa CRD

## 0.3.14
* Update policy examples to have consistent indentation

## 0.3.13
* Add additional policy examples related to CVE-2021-43816

## 0.3.12
* Update Go modules

## 0.3.11
* Add some logging

## 0.3.10
* Add additional example policies for roll-out strategies

## 0.3.9
* Bump alpine to 3.15

## 0.3.8
* Bump go modules

## 0.3.7
* rebuild to fix CVEs in alpine:3.14

## 0.3.6
* Update `label-required` policy example

## 0.3.5
* Bump dependencies and rebuild

## 0.3.4
* rebuild to fix CVEs in alpine:3.14

## 0.3.3
* rebuilt to fix CVEs in alpine 3.14

## 0.3.2
* update Go modules

## 0.3.1
* Update Go and modules

## 0.3.0
* update go dependencies

## 0.2.23
* Bump Alpine to 3.14

## 0.2.22

* Add `cert-manager` policy example

## 0.2.21

* Ignore custom checks created by another Insights Agent.

## 0.2.20

* Add `external-probes` policy

## 0.2.19

* Update alpine image

## 0.2.18

* add some more examples

## 0.2.17

* Reformat policies into .rego files

## 0.2.16

* Check for already exists error

## 0.2.15

* Fixed typo on remediation

## 0.2.14

* Added additional example policies for vulnerabilities.
* Fixed typo on remediation

## 0.2.13

* Added additional example policies

## 0.2.12

* Fix a bug when using files as source for Kube client

## 0.2.11
* Code refactor

## 0.2.10
* Added tests for examples

## 0.2.8
* Refactoring code

## 0.2.6
* Update examples

## 0.2.3
* Refresh checks before retrieving them
* Added some logging

## 0.2.2
* Fixed bug for null parameters

## 0.2.1
* Added examples

## 0.2.0
* Dynamically load policies

## 0.1.0
* Initial release
