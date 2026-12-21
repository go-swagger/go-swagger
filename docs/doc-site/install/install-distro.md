---
title: Install from distribution package
weight: 20
description: Installation instructions for go-swagger, from a distribution package
# badges are links: the relearn lightbox would wrap each image in a second link, which drops the badge's own
imageEffects:
  lightbox: false
---

`go-swagger` packages for linux distributions are shipped courtesy of the [CloudSmith](https://broadcasts.cloudsmith.com/go-swagger/go-swagger) service.

The repositories serve packages for `amd64` (`x86_64`) and `arm64` (`aarch64`): `apt`, `dnf` and `apk` pick the one for
your machine. Packages for `armv6`, `ppc64le` and `s390x` are attached to each [GitHub release](https://github.com/go-swagger/go-swagger/releases).

Cloudsmith publishes its own [setup instructions](https://cloudsmith.io/~go-swagger/repos/go-swagger/setup/) for our
repository, including a one-line setup script for each format. The steps below do the same by hand.

{{% callout style="warning" %}}
At this moment, we do not support pre-packaged binaries for Windows.
{{% /callout %}}

## Installing from distribution package

{{< tabs groupid="distroInstallType" >}}
{{% tab title="Linux deb (Ubuntu, Debian)" %}}

### Debian packages ![debian logo](images/debian.png)

[![Download](https://api.cloudsmith.io/v1/badges/version/go-swagger/go-swagger/deb/go-swagger/latest/a=amd64;d=any-distro%252Fany-version;t=binary/?render=true&show_latest=true)](https://cloudsmith.io/~go-swagger/repos/go-swagger/packages/detail/deb/go-swagger/latest/a=amd64;d=any-distro%252Fany-version;t=binary/)

This package will work for any Debian. The only file it contains gets copied to `/usr/bin`

Cloudsmith's instructions: [deb setup](https://cloudsmith.io/~go-swagger/repos/go-swagger/setup/#formats-deb)

* Update and install prerequisite packages
```cmd
sudo apt update
sudo apt install -y apt-transport-https gnupg curl debian-keyring debian-archive-keyring
```

* Register our GPG signing key and the repository source
```cmd
curl -1sLf 'https://dl.cloudsmith.io/public/go-swagger/go-swagger/gpg.2F8CB673971B5C9E.key' | sudo gpg --dearmor -o /usr/share/keyrings/go-swagger-go-swagger-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/go-swagger/go-swagger/config.deb.txt?distro=any-distro&codename=any-version' | sudo tee /etc/apt/sources.list.d/go-swagger-go-swagger.list
```

* Install

```cmd
sudo apt update 
sudo apt install go-swagger
```

{{% callout style="warning" %}}
If you already had package `swagger` installed from a previous release, please remove it first (the package name has changed from `swagger` to `go-swagger`):

```cmd
sudo apt remove swagger
```
{{% /callout %}}

{{% /tab %}}

{{% tab title="Linux rpm (CentOS, Fedora, Suse)" %}}
### RPM packages ![fedora logo](images/fedora.png)
[![Download](https://api.cloudsmith.io/v1/badges/version/go-swagger/go-swagger/rpm/go-swagger/latest/a=x86_64;d=any-distro%252Fany-version;t=binary/?render=true&show_latest=true)](https://cloudsmith.io/~go-swagger/repos/go-swagger/packages/detail/rpm/go-swagger/latest/a=x86_64;d=any-distro%252Fany-version;t=binary/)

This package should work on any distro that wants RPM packages. The only file it contains gets copied to `/usr/bin`

Cloudsmith's instructions: [rpm setup](https://cloudsmith.io/~go-swagger/repos/go-swagger/setup/#formats-rpm)

* Update and install prerequisite packages

```cmd
dnf install -y yum-utils
```

* Register our GPG signing key

```cmd
rpm --import 'https://dl.cloudsmith.io/public/go-swagger/go-swagger/gpg.2F8CB673971B5C9E.key'
```

* Install

```cmd
curl -1sLf 'https://dl.cloudsmith.io/public/go-swagger/go-swagger/config.rpm.txt?distro=any-distro&codename=any-version' > /tmp/go-swagger-go-swagger.repo
dnf config-manager --add-repo '/tmp/go-swagger-go-swagger.repo'
dnf -q makecache -y --disablerepo='*' --enablerepo='go-swagger-go-swagger' --enablerepo='go-swagger-go-swagger-source'
dnf install -y go-swagger
```

{{% callout style="warning" %}}
If you already had package `swagger` installed from a previous release, please remove it first (the package name has changed from `swagger` to `go-swagger`):

```cmd
dnf remove swagger
```
{{% /callout %}}
{{% /tab %}}

{{% tab title="Alpine Linux (apk)" %}}
### Alpine packages ![alpine logo](images/alpine.png)

This package works on any Alpine release. The only file it contains gets copied to `/usr/bin`

Cloudsmith's instructions: [alpine setup](https://cloudsmith.io/~go-swagger/repos/go-swagger/setup/#formats-alpine)

* Register our repository signing key and the repository
```cmd
wget -qO /etc/apk/keys/go-swagger@go-swagger-EB8028EFE35B32AD.rsa.pub 'https://dl.cloudsmith.io/public/go-swagger/go-swagger/rsa.EB8028EFE35B32AD.key'
echo 'https://dl.cloudsmith.io/public/go-swagger/go-swagger/alpine/any-version/main' >> /etc/apk/repositories
```

* Install

```cmd
apk update
apk add go-swagger
```

To install a package downloaded from a [GitHub release](https://github.com/go-swagger/go-swagger/releases) instead,
register our package signing key first. The release attaches it as `go-swagger.rsa.pub`: it is the key that signs our
deb and rpm packages too.

```cmd
wget -qO /etc/apk/keys/go-swagger.rsa.pub 'https://github.com/go-swagger/go-swagger/releases/latest/download/go-swagger.rsa.pub'
apk add ./swagger-*.apk
```

{{% /tab %}}
{{< /tabs >}}

## Uninstall

{{< tabs groupid="distroInstallType" >}}
{{% tab title="Linux deb (Ubuntu, Debian)" %}}

Remove the package, then the repository source and the signing key, so that `apt update` stops fetching from it:

```cmd
sudo apt remove go-swagger
sudo rm /etc/apt/sources.list.d/go-swagger-go-swagger.list
sudo rm /usr/share/keyrings/go-swagger-go-swagger-archive-keyring.gpg
sudo apt update
```

{{% /tab %}}
{{% tab title="Linux rpm (CentOS, Fedora, Suse)" %}}

Remove the package, then the repository file that `dnf config-manager --add-repo` copied into `/etc/yum.repos.d`:

```cmd
sudo dnf remove -y go-swagger
sudo rm /etc/yum.repos.d/go-swagger-go-swagger.repo
```

{{% /tab %}}
{{% tab title="Alpine Linux (apk)" %}}

Remove the package, then the repository line and the signing key:

```cmd
apk del go-swagger
sed -i '\|dl.cloudsmith.io/public/go-swagger/go-swagger|d' /etc/apk/repositories
rm /etc/apk/keys/go-swagger@go-swagger-EB8028EFE35B32AD.rsa.pub
```

{{% /tab %}}
{{< /tabs >}}

<!-- TODO msi package for windows -->
