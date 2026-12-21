---
title: Install from Docker
date: 2023-01-01T01:01:01-08:00
weight: 20
description: Installation instructions for go-swagger, from a docker image
# badges are links: the relearn lightbox would wrap each image in a second link, which drops the badge's own
imageEffects:
  lightbox: false
---

## Running from Docker

{{% callout style="info" %}}
We release current master as docker images too.

Images are built for the following architectures:
- linux/amd64
- linux/arm/v7
- linux/arm64
- linux/ppc64le
- linux/s390x
{{% /callout %}}

### Docker image

First grab the image:

1. From quay.io [![quay.io image](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fquay.io%2Fapi%2Fv1%2Frepository%2Fgoswagger%2Fswagger%2Ftag%2F%3Flimit%3D1%26onlyActiveTags%3Dtrue%26filter_tag_name%3Dlike%3Av&label=quay.io%20images&query=%24.tags[:1].name)](https://quay.io/repository/goswagger/swagger?tab=tags) [![quay.io latest master](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fquay.io%2Fapi%2Fv1%2Frepository%2Fgoswagger%2Fswagger%2Ftag%2F%3Flimit%3D1%26onlyActiveTags%3Dtrue%26filter_tag_name%3Dlike%3Amaster&label=quay.io%20images&query=%24.tags[:1].name)](https://quay.io/repository/goswagger/swagger?tab=tags)

```cmd
docker pull quay.io/goswagger/swagger
```

or 

2. From Github registry [![ghcr.io image](https://ghcr-badge.egpl.dev/go-swagger/go-swagger/latest_tag?trim=major&ignore=sha-*&label=ghcr.io%20image)](https://github.com/orgs/go-swagger/packages/container/go-swagger/versions) [![ghcr.io latest master](https://ghcr-badge.egpl.dev/go-swagger/go-swagger/tags?trim=major&ignore=sha-%2A,v%2A,%5B0-9%5D%2A,publish%2A,latest&label=ghcr.io%20image)](https://github.com/orgs/go-swagger/packages/container/go-swagger/versions)

```cmd
docker pull ghcr.io/go-swagger/go-swagger
```

or

3. From Docker Hub [![Docker Hub image](https://img.shields.io/docker/v/goopenapi/go-swagger?sort=semver&label=Docker%20Hub%20image&logo=docker)](https://hub.docker.com/r/goopenapi/go-swagger/tags)

```cmd
docker pull goopenapi/go-swagger
```

Docker Hub gets the release tags, `latest`, `master` and `edge`, but not the `sha-*` tags of each master build.


{{< tabs groupid="dockerInstallType" >}}
{{% tab title="MacOS/Linux" %}}
#### For Mac and Linux users

```sh
IMAGE="quay.io/goswagger/swagger"    # or "ghcr.io/go-swagger/go-swagger", or "goopenapi/go-swagger"
alias swagger='docker run --rm -it --user "$(id -u):$(id -g)" -v "$PWD:$PWD" -w "$PWD" '"$IMAGE"
swagger version
```

The alias mounts the current directory at the same path in the container, and runs `swagger` there. The container
sees nothing outside that directory. Run the alias from the directory that holds everything the command reads or
writes:

* the spec, and the files its `$ref`s point to (`../common.yaml` is not visible);
* the target of generation, and its `go.mod`: run code generation from the root of your module.

An older version of this alias mounted `$HOME` instead. It fails in any directory outside `$HOME`: the working
directory is empty in the container, and `swagger` cannot find the spec.

{{% /tab %}}
{{% tab title="Windows" %}}
#### For windows users

```cmd
REM or ghcr.io/go-swagger/go-swagger, or goopenapi/go-swagger
set IMAGE=quay.io/goswagger/swagger
docker run --rm -it -v %CD%:/app -w /app %IMAGE%
```

You can put the following in a file called **swagger.bat** and include it in your path environment variable to act as an alias.

```cmd
@echo off
REM or ghcr.io/go-swagger/go-swagger, or goopenapi/go-swagger
set IMAGE=quay.io/goswagger/swagger
echo.
docker run --rm -it -v %CD%:/app -w /app %IMAGE% %*
```
{{% /tab %}}

{{< /tabs >}}

## Serve a spec from the container

`swagger serve` opens a browser, and fails in a container with `no screen found`. Pass `--no-open` and a fixed port,
and publish that port:

```sh
docker run --rm -p 8080:8080 -v "$PWD:$PWD" -w "$PWD" quay.io/goswagger/swagger \
  serve --no-open --port 8080 ./swagger.yaml
```

Then open `http://localhost:8080/docs`.

## Uninstall

Remove the alias from your shell profile, or the `swagger.bat` file from your path, then remove the image:

```sh
docker rmi quay.io/goswagger/swagger          # or ghcr.io/go-swagger/go-swagger, or goopenapi/go-swagger
```
