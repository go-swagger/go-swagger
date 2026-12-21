---
title: Installing
weight: 30
description: Installation instructions
# badges are links: the relearn lightbox would wrap each image in a second link, which drops the badge's own
imageEffects:
  lightbox: false
---
[![GitHub Downloads (all assets, latest release)](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fapi.github.com%2Frepos%2Fgo-swagger%2Fgo-swagger%2Freleases%2Flatest&label=Latest%20release&query=%24.tag_name)](https://github.com/go-swagger/go-swagger/releases/latest)

## Installing `go-swagger`

`go-swagger` releases are distributed as binaries that are built from [tags](https://github.com/go-swagger/go-swagger/tags).

Each release is published as a [github release](https://github.com/go-swagger/go-swagger/releases),
with source tarballs, binaries, RPM and DEB packages

A multi-arch docker image is published on Quay.io, ghcr.io and Docker Hub.

<!-- a `brew` recipe. TODO: must be reinstated, currently broken -->

{{% callout style="info" %}}
`go-swagger` works on all unix platforms as well as Windows OS.

After a successful installation, make sure that your development environment meets [the prerequisites](../use-cases/codegen/requirements.md).

To complete `swagger` commands in your shell, see [Shell completion](../usage/cli_helpers.md). In bash, add
`source <(swagger completion bash)` to your `~/.bashrc`.
{{% /callout %}}

Feel free to post issues if you think we should extend the list of supported platforms or distros.

At this moment, we plan to extend available installations to:

* brew tap (used to work, broken now)
* apk packages in the official Alpine Linux repositories. Today, `apk` installs go-swagger from our repository on
  Cloudsmith: see [Install from distribution package](install-distro.md)

{{< pages display="cards" description="true" >}}
