[![Moov Banner Logo](https://user-images.githubusercontent.com/20115216/104214617-885b3c80-53ec-11eb-8ce0-9fc745fb5bfc.png)](https://github.com/moov-io)

<p align="center">
  <a href="https://slack.moov.io/">Community</a>
  ·
  <a href="https://moov.io/blog/">Blog</a>
  <br>
  <br>
</p>

[![Build Status](https://github.com/moov-io/bankcron/workflows/Go/badge.svg)](https://github.com/moov-io/bankcron/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/bankcron)](https://goreportcard.com/report/github.com/moov-io/bankcron)
[![Repo Size](https://img.shields.io/github/languages/code-size/moov-io/bankcron?label=project%20size)](https://github.com/moov-io/bankcron)
[![Apache 2 License](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/bankcron/master/LICENSE)
[![Slack Channel](https://img.shields.io/badge/Slack-Moov-e01563?logo=slack)](https://slack.moov.io/)
[![Docker Pulls](https://img.shields.io/docker/pulls/moov/bankcron)](https://hub.docker.com/r/moov/bankcron)
[![GitHub Stars](https://img.shields.io/github/stars/moov-io/bankcron)](https://github.com/moov-io/bankcron)
[![Twitter](https://img.shields.io/twitter/follow/moov?style=social)](https://twitter.com/moov?lang=en)

# moov-io/bankcron
Moov's mission is to give developers an easy way to create and integrate bank processing into their own software products. Our open source projects are each focused on solving a single responsibility in financial services and designed around performance, scalability, and ease of use.

`bankcron` is a wrapper around typical bash/shell commands to only run them on banking days. This is useful for processes which should only run on days when federal banks are open.

## Table of contents

- [Project status](#project-status)
- [Usage](#usage)
  - [Install](#install)
  - [Command line](#command-line)
  - [Docker](#docker)
  - [Docker Compose](#docker-compose)
  - [Kubernetes CronJob](#kubernetes-cronjob)
  - [crontab](#crontab)
  - [Output and exit codes](#output-and-exit-codes)
  - [Banking days and timezones](#banking-days-and-timezones)
- [Configuration settings](#configuration-settings)
- [Getting help](#getting-help)
- [Supported and tested platforms](#supported-and-tested-platforms)
- [Contributing](#contributing)

## Project status

bankcron is used in production at Moov. Please star the project if you are interested in its progress. If you have questions, issues or feature requests please open an issue or contact us.

## Usage

bankcron wraps a command and runs it only on Federal Reserve banking days. It is designed for Kubernetes CronJobs and crontab entries.

### Install

Install the latest release with Go 1.26 or newer:

```
go install github.com/moov-io/bankcron@latest
```

Or download a release archive for your platform from the [GitHub releases](https://github.com/moov-io/bankcron/releases) page. v0.4.1 and later use the archive name `bankcron_<version>_<os>_<arch>.tar.gz`.

Linux amd64 example:

```sh
VERSION=0.5.3
curl -sSLO "https://github.com/moov-io/bankcron/releases/download/v${VERSION}/bankcron_${VERSION}_linux_amd64.tar.gz"
curl -sSLO "https://github.com/moov-io/bankcron/releases/download/v${VERSION}/bankcron_${VERSION}_checksums.txt"
grep "bankcron_${VERSION}_linux_amd64.tar.gz" "bankcron_${VERSION}_checksums.txt" | sha256sum -c -
tar -xzf "bankcron_${VERSION}_linux_amd64.tar.gz"
sudo mv bankcron /usr/local/bin/
```

### Command line

```
$ bankcron curl -v -L https://moov.io

<!doctype html>
...
```

`bankcron --help` prints usage. `bankcron --version` prints the version.

### Docker

We publish the public Docker image [`moov/bankcron`](https://hub.docker.com/r/moov/bankcron/) on Docker Hub. We also publish the OpenShift image [`quay.io/moov/bankcron`](https://quay.io/repository/moov/bankcron?tab=tags) on Quay.io.

Each image is a runtime image with entrypoint `/bin/bankcron`. Both images include a shell and `curl`. Starting after `v0.5.3`, `bankcron` embeds the IANA timezone database so non-UTC `TZ` values work for the banking-day check in both images:

- `moov/bankcron` is based on Alpine Linux. It includes system `tzdata` and runs as user `moov` (UID `1000`).
- `quay.io/moov/bankcron` is based on Red Hat UBI 9 minimal. It runs as `root` by default. OpenShift assigns a random UID at runtime. The image does not ship `/usr/share/zoneinfo` for wrapped commands. Run `microdnf reinstall -y tzdata` in a derived image if the wrapped command needs local time.

```sh
docker run --rm -e TZ=America/Chicago moov/bankcron:v0.5.3 -- curl -v -L https://moov.io

<!doctype html>
...
```

A leading `--` after the image name is optional. bankcron removes it before it runs the command.

To wrap a different binary, copy it into a derived image or mount it into the container. The wrapped binary must be executable and compatible with the image base:

- For `moov/bankcron`, use a static binary or an Alpine/musl binary. Mounted files must be readable and executable by UID `1000`.
- For `quay.io/moov/bankcron`, use a static binary or a glibc-compatible binary.

```dockerfile
FROM moov/bankcron:v0.5.3
COPY my-job /usr/local/bin/my-job
```

```sh
docker run --rm -e TZ=America/Chicago -v "$PWD/my-job:/usr/local/bin/my-job:ro" moov/bankcron:v0.5.3 -- my-job
```

### Docker Compose

Use `command` to set the wrapped command:

```yaml
services:
  banking-day-job:
    image: moov/bankcron:v0.5.3
    environment:
      TZ: America/Chicago
    command: ["curl", "-sS", "-L", "https://moov.io"]
```

### Kubernetes CronJob

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: example-banking-day-job
spec:
  schedule: "0 8 * * *"
  concurrencyPolicy: Forbid
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: Never
          containers:
            - name: job
              image: moov/bankcron:v0.5.3
              args: ["curl", "-sS", "-L", "https://moov.io"]
              env:
                - name: TZ
                  value: America/Chicago
```

The schedule can run every calendar day. On weekends and Federal Reserve holidays, bankcron logs that it is skipping and exits 0, so the CronJob succeeds without running the command.

### crontab

```
# Run at 08:00 America/Chicago every calendar day.
# bankcron exits 0 on non-banking days and does not run the job.
0 8 * * * TZ=America/Chicago /usr/local/bin/bankcron /path/to/job
```

### Output and exit codes

bankcron writes its own log lines (startup, skip, and errors) to stderr. The wrapped command's stdin, stdout, and stderr are connected to bankcron's stdin, stdout, and stderr and are streamed while the command runs.

On Unix, when stdin is not a terminal, bankcron runs the command in its own process group, forwards `SIGTERM`, `SIGINT`, `SIGHUP`, and `SIGQUIT` to that process group, and waits for the command to exit. When stdin is a terminal, bankcron keeps the command in the foreground process group and forwards `SIGTERM`. Each signal is forwarded once without escalating to `SIGKILL`.

Exit codes:

- `0` — the command succeeded, or today is not a banking day (bankcron logs `skipping since it's not a banking day` and does not run the command)
- `1` — bankcron itself failed (for example, no command was given, `TZ` is invalid, or the command could not be started)
- `N` — the command exited with status `N`
- `128 + S` — the command was terminated by signal `S` (Unix)

This is a behavior change. Earlier releases buffered the command's stdout and wrote it as one log field on stderr, sent the command's stderr to stdout, discarded stdout when the command failed, and exited `1` for every command failure.

### Banking days and timezones

A banking day is a weekday that is not a US Federal Reserve Bank holiday. bankcron uses [moov-io/base](https://github.com/moov-io/base) (and [rickar/cal](https://github.com/rickar/cal)) for this calendar. Weekends are not banking days. When a holiday falls on Saturday, Federal Reserve Banks stay open the preceding Friday. When a holiday falls on Sunday, they are closed the following Monday. See the [Federal Reserve holiday schedule](https://www.frbservices.org/about/holiday-schedules/).

The default timezone is UTC. Set `TZ` to the IANA timezone where you want the banking day evaluated (for example `America/Chicago` or `America/New_York`). This matters at day boundaries: a Friday 19:00 America/Chicago run is Saturday 01:00 UTC, so with the default timezone the job is skipped.

## Configuration settings

| Environmental Variable | Description | Default |
|-----|-----|-----|
| `LOG_FORMAT` | Format for logging lines to be written as. | Options: `json`, `plain` - Default: `plain` |
| `TZ` | IANA timezone location used to decide the banking day. Example: `America/Chicago`. | `UTC` |

## Getting help

 channel | info
 ------- | -------
Twitter [@moov](https://twitter.com/moov)	| You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
[GitHub Issue](https://github.com/moov-io/bankcron/issues/new) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel (`#infra`) to have an interactive discussion about the development of the project.

## Supported and tested platforms

Release archives are published for:

- Linux: amd64, arm64, and 386
- macOS: amd64 and arm64
- Windows: amd64, arm64, and 386

linux/arm64 covers 64-bit Raspberry Pi and other 64-bit ARM hosts. The release does not include 32-bit ARM (armv6 or armv7) builds.

## Contributing

Yes please! Please review our [Contributing guide](CONTRIBUTING.md) and [Code of Conduct](CODE_OF_CONDUCT.md) to get started! Check out our [issues for first time contributors](https://github.com/moov-io/bankcron/contribute) for something to help out with.

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.26 or newer. See [Golang's install instructions](https://go.dev/doc/install) for help setting up Go. You can download the source code and we offer [tagged and released versions](https://github.com/moov-io/bankcron/releases/latest) as well. We highly recommend you use a tagged release for production.

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details.
