## v0.5.4 (Released 2026-12-29)

BUG FIXES

- fix: embed the IANA timezone database (`time/tzdata`) so non-UTC `TZ` values work without system zoneinfo files (#168)

BUILD

- fix(deps): update module github.com/moov-io/base to v0.69.4 (#170)
- build(deps): bump the github-actions group with 2 updates (#167)

## v0.5.3 (Released 2026-12-22)

BUILD

- fix(deps): update module github.com/moov-io/base to v0.69.3 (#166)
- build(deps): bump the github-actions group with 2 updates (#165)
- fix(deps): update module github.com/moov-io/base to v0.69.2 (#164)

## v0.5.2 (Released 2026-12-17)

BUILD

- fix(deps): update module github.com/moov-io/base to v0.69.1 (#163)

## v0.5.1 (Released 2026-12-10)

BUILD

- build: update moov-io modules (#162)
- chore(deps): update go toolchain directive to v1.27.5 (#161)
- ci: bump the zizmor reusable workflow pin (#160)
- ci: use Dependabot for GitHub Actions updates (#159)
- chore(deps): update alpine docker tag to v3.25 (#158)

## v0.5.0 (Released 2026-12-02)

BUG FIXES

- fix: strip a leading `--` before the command
- fix: pass the command stdin, stdout and stderr to the bankcron process streams, and stream the output while the command runs. bankcron writes only its own log lines. This changes the log shape. Earlier releases wrote the command stdout as one log field on stderr and sent the command stderr to stdout.
- fix: when the command returns `*exec.ExitError`, exit with the command exit code. Other errors still exit 1. A skip on a non-banking day still exits 0.
- fix: set `Version` with `-X main.Version` from the git tag. Image tags come from `git describe`.

IMPROVEMENTS

- feat: add `--help` and `--version`
- docs: add the Apache 2.0 LICENSE and NOTICE files
- docs: record the default timezone (UTC), the banking-day rules, skip semantics, CronJob and crontab examples, and that the moov/bankcron image is a runtime image
- docs: require Go 1.26 or newer, fix broken links, and remove unused `EXPOSE` ports and the unused `zoneinfo.zip` copy

BUILD

- build: run `go fmt .` only, so the OpenShift image can build
- Update the Go dependencies to their latest versions, including moov-io/base v0.68.4

## v0.4.1 (Released 2026-03-02)

BUILD

- build: switch to goreleaser

## v0.4.0 (Released 2026-03-02)

BUILD

- chore(deps): update alpine docker tag to v3.23
- chore(deps): update Go to 1.25
- fix(deps): update module github.com/moov-io/base to v0.61.1
- fix(deps): update module github.com/stretchr/testify to v1.11.1
- chore(deps): update GitHub Actions

## v0.3.3 (Released 2024-04-05)

BUILD

- chore(deps): update alpine docker tag to v3.19
- chore(deps): update golang docker tag to v1.22
- fix(deps): update module github.com/moov-io/base to v0.48.5
- fix(deps): update module github.com/stretchr/testify to v1.9.0

## v0.3.2 (Released 2023-11-13)

BUILD

- fix(deps): update module github.com/moov-io/base to v0.48.2

## v0.3.1 (Released 2023-10-26)

IMPROVEMENTS

- fix: replace printf with logger

BUILD

- chore(deps): update golang docker tag to v1.21
- fix(deps): update module github.com/moov-io/base to v0.47.0

## v0.3.0 (Released 2023-07-21)

BUILD

- build: fix openshift container, upgrade to ubi9
- chore(deps): update alpine docker tag to v3.18
- chore(deps): update golang docker tag to v1.20
- fix(deps): update module github.com/moov-io/base to v0.45.1
- fix(deps): update module github.com/stretchr/testify to v1.8.4

## v0.2.0 (Released 2022-09-20)

BUILD

- chore(deps): update module go to 1.19
- fix(deps): update module github.com/moov-io/base to v0.35.0
- fix(deps): update module github.com/stretchr/testify to v1.8.0

## v0.1.6 (Released 2022-06-28)

IMPROVEMENTS

- fix(deps): update module github.com/moov-io/base to v0.31.1
- fix(deps): update module github.com/stretchr/testify to v1.7.5

## v0.1.5 (Released 2022-03-09)

BUILD

- fix(deps): update module github.com/moov-io/base to v0.28.1

## v0.1.4 (Released 2021-12-03)

BUG FIXES

- fix: include timezone database in final container

## v0.1.3 (Released 2021-12-02)

IMPROVEMENTS

- feat: include a proper shell and pre-install curl

## v0.1.2 (Released 2021-12-02)

Initial release
