### How it works

`swagger self-update` replaces the running binary with the binary of the latest
[GitHub release](https://github.com/go-swagger/go-swagger/releases/latest), or of the release given by `--version`.
It downloads `swagger_{os}_{arch}` and checks its SHA-256 against `go-swagger-checksums.txt` from the same release. This
protects against a corrupted download, not against a tampered release. Each release asset also has a GPG signature
(`.sig`), which `self-update` does not check.

It replaces the running binary, however it was built: a release binary, `go install` or a build from source. A build
from a local checkout gets a pseudo-version from git, such as `v0.38.1-0.20261222174702-880d9510fd92`, which is newer
than v0.38.0. A build without git information has no version: `self-update` then installs the latest release.

It refuses to replace a binary that a package manager owns, and prints how to upgrade it instead:

| Install | Upgrade with |
|---|---|
| deb, rpm or apk package, docker image (`/usr/bin/swagger`) | your package manager, or `docker pull` |
| Homebrew | `brew` |

Use `--force` to replace such a binary anyway, or to reinstall the same version. Use `--dry-run` to download and check
the binary without replacing it.

You need write access to the directory of the binary: run the command with `sudo` for a binary in `/usr/local/bin`.

On Windows, the running `swagger.exe` cannot be overwritten. `self-update` renames it to `swagger.exe.old` and moves
the new binary in. The next `self-update` deletes `swagger.exe.old`.

### Example

```cmd
swagger version --check
swagger self-update
```
