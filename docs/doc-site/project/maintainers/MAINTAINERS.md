---
title: Maintainer's Guide
description: General guidelines for maintainers
weight: 1
---

{{% callout primary "TL;DR" "meteor" %}}
> Comprehensive guide for maintainers covering repository structure, CI/CD workflows, release procedures, and development practices.
> Essential reading for anyone contributing to or maintaining this project.
{{% /callout %}}

## Repo structure

This project is a single go module: `github.com/go-swagger/go-swagger`.

## Repo configuration

* Default branch: master
* Protected branches: master
* Branch protection rules:
  * require pull requests and approval
  * required status checks: 
    - DCO (simple email sign-off)
    - Lint
    - All tests completed
* Auto-merge enabled (used for dependabot updates and other auto-merged PR's, e.g. contributors update)

## Continuous Integration

### Code Quality checks

* meta-linter: [golangci-lint][golangci-url]
* linter config: [`.golangci.yml`][linter-config] (see our [posture][style-doc] on linters)
* Code quality assessment: [CodeFactor][codefactor-url]
* Code quality badges
  * [go report card][gocard-url]
  * [CodeFactor][codefactor-url]

> **NOTES**
>
> codefactor inherits roles from github. There is no need to create a dedicated account.
>
> The codefactor app is installed at the organization level (`github.com/go-swagger`).
>
> There is no special token to setup in github for CI usage.

### Testing

* Test reports
  * Uploaded to codecov: <https://app.codecov.io/analytics/gh/go-swagger>
* Test coverage reports
  * Uploaded to codecov: <https://app.codecov.io/gh/go-swagger>

Coverage threshold status is informative and not blocking.
This is because the thresholds are difficult to tune and codecov oftentimes reports false negatives
or may fail to upload coverage.

All tests use our fork of `stretchr/testify`: `github.com/go-openapi/testify`.
This allows for minimal test dependencies.

> **NOTES**
>
> codecov inherits roles from github. There is no need to create a dedicated account.
> However, there is only 1 maintainer allowed to be the admin of the organization on codecov
> with their free plan.
>
> The codecov app is installed at the organization level (`github.com/go-swagger`).
>
> There is no special token to setup in github for CI usage.
> A organization-level token used to upload coverage and test reports is managed at codecov:
> no setup is required on github.

### Automated updates

* dependabot
  * configuration: [`dependabot.yaml`][dependabot-config]

  Principle:

  * dependabot applies updates and security patches to the github-actions and golang ecosystems.
  * all updates from "trusted" dependencies (github actions, golang.org packages, go-openapi packages
    are auto-merged if they successfully pass CI.

* go version updates

  Principle:

  * we support the 2 latest minor versions of the go compiler (`stable`, `oldstable`)
  * `go.mod` should be updated (manually) whenever there is a new go minor release
    (e.g. every 6 months).

  > This means that our projects always have a 6 months lag to enforce new features from the go compiler.
  >
  > However, new features of go may be used with a "go:build" tag: this allows users of the newer
  > version to benefit the new feature while users still running with `oldstable` use another version
  > that still builds.

* contributors
  * a [`CONTRIBUTORS.md`][contributors-doc] file is updated weekly, with all-time contributors to the repository
  * the `github-actions[bot]` posts a pull request to do that automatically
  * at this moment, this pull request is not auto-approved/auto-merged (bot cannot approve its own PRs)

### Vulnerability scanners

There are 3 complementary scanners - obviously, there is some overlap, but each has a different focus.

* GitHub `CodeQL` <https://github.com/github/codeql>
* `trivy` <https://trivy.dev/docs/latest/getting-started>
* `govulnscan` <https://go.dev/blog/govulncheck>

None of these tools require an additional account or token.

Github CodeQL configuration is set to "Advanced", so we may collect a CI status for this check (e.g. for badges).

Scanners run on every commit to master and at least once a week.

Reports are centralized in github security reports for code scanning tools.

## Releases

A release is cut by pushing a semver tag (`v{major}.{minor}.{patch}`) to the master branch.
The `release.yml` workflow then builds and publishes the release: signed binaries, deb and rpm packages,
Docker images, the documentation site and the release notes.
See the [CI workflows README][workflows-doc] for the details.

* release notes generator: git-cliff <https://git-cliff.org/docs/>
* configuration: [`.cliff.toml`][local-cliff-config]

Commits from maintainers are preferably PGP-signed.

Tags are preferably PGP-signed.

> We want our releases to show as "verified" on github.

The tag message introduces the release notes (e.g. a summary of this release).

The release notes generator does not assume that commits are necessarily "conventional commits".

## Other files

Standard documentation:

* [CONTRIBUTING.md][contributing-doc] guidelines
* [DCO.md][dco-doc] terms for first-time contributors to read
* [CODE_OF_CONDUCT.md][coc-doc]
* [SECURITY.md][security-doc] policy: how to report vulnerabilities privately
* [LICENSE][license-doc] terms

Reference documentation (released):
* [pkg.go.dev (fka godoc)][godoc-url]

<!-- links to references -->
[linter-config]: https://github.com/go-swagger/go-swagger/blob/master/.golangci.yml
[local-cliff-config]: https://github.com/go-swagger/go-swagger/blob/master/.cliff.toml
[workflows-doc]: https://github.com/go-swagger/go-swagger/blob/master/.github/workflows/README.md
[dependabot-config]: https://github.com/go-swagger/go-swagger/blob/master/.github/dependabot.yaml
[gocard-url]: https://goreportcard.com/report/github.com/go-swagger/go-swagger
[codefactor-url]: https://www.codefactor.io/repository/github/go-swagger/go-swagger
[golangci-url]: https://golangci-lint.run/
[godoc-url]: https://pkg.go.dev/github.com/go-swagger/go-swagger
[contributors-doc]: https://github.com/go-swagger/go-swagger/blob/master/CONTRIBUTORS.md
[contributing-doc]: https://github.com/go-swagger/go-swagger/blob/master/.github/CONTRIBUTING.md
[dco-doc]: https://github.com/go-swagger/go-swagger/blob/master/.github/DCO.md
[style-doc]: https://github.com/go-swagger/go-swagger/blob/master/.github/STYLE.md
[coc-doc]: https://github.com/go-swagger/go-swagger/blob/master/CODE_OF_CONDUCT.md
[security-doc]: https://github.com/go-swagger/go-swagger/blob/master/SECURITY.md
[license-doc]: ../LICENSE.md
