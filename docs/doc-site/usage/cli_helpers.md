---
title: Shell completion
weight: -1
description: shell autocompletion for the go-swagger CLI
---
## Shell completion

`swagger completion` prints a completion script for bash, zsh, fish or PowerShell. The script runs `swagger` to
complete the command line, so it always matches the version of `swagger` you run: commands, subcommands, options and
their descriptions. Where `swagger` has nothing to offer, such as the spec file of `swagger validate`, the shell
completes file names.

With no shell named, `swagger completion` uses the shell in `$SHELL`. `$SHELL` is your login shell, so name the shell
in your startup files.

Start a new shell after the setup.

### Bash

The script needs the `bash-completion` package, which most distributions install and load by default.

Add this line to your `~/.bashrc`:

```cmd
source <(swagger completion bash)
```

Or write the script where `bash-completion` loads it when you first complete `swagger`:

```cmd
mkdir -p ~/.local/share/bash-completion/completions
swagger completion bash > ~/.local/share/bash-completion/completions/swagger
```

Without `bash-completion`, let bash run `swagger` directly. This shows no descriptions:

```cmd
complete -o default -C swagger swagger
```

### Zsh

Add this line to your `~/.zshrc`, after `compinit`:

```cmd
source <(swagger completion zsh)
```

Or write the script as `_swagger` in a directory of your `$fpath`:

```cmd
swagger completion zsh > "${fpath[1]}/_swagger"
```

### Fish

```cmd
swagger completion fish > ~/.config/fish/completions/swagger.fish
```

### PowerShell

Add this line to your PowerShell profile:

```cmd
swagger completion powershell | Out-String | Invoke-Expression
```

### Without descriptions

`swagger completion --no-descriptions` prints a script that completes without descriptions.

### Limits

`swagger` does not complete the values of options that take a fixed list, such as `--flavor` of `swagger serve`.
