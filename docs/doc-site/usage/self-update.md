---
title: "self-update"
description: "update swagger to the latest release"
weight: 33
---

## self-update

```cmd
Usage:
  swagger [OPTIONS] self-update [self-update-OPTIONS]

replace the running swagger binary with a release binary from GitHub, after checking its sha256

Application Options:
  -q, --quiet                  silence logs
      --log-output=LOG-FILE    redirect logs to file

Help Options:
  -h, --help                   Show this help message

[self-update command options]
          --version=           install this release instead of the latest one, such as v0.38.0
          --dry-run            download and check the release binary, but do not replace the running one
          --force              replace a binary installed by a package or Homebrew, or reinstall the same version

```

{{% include file="self-update_include.md" %}}
