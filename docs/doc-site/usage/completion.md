---
title: "completion"
description: "print the shell completion script"
weight: 2
---

## completion

```cmd
Usage:
  swagger [OPTIONS] completion [completion-OPTIONS] [shell]

Print the shell completion script for swagger.

With no shell, the command uses the name of the shell in $SHELL (powershell on Windows when $SHELL is not set). $SHELL is your
login shell: name the shell in your startup files.

Bash: add this line to ~/.bashrc:
source <(swagger completion bash)

Or write the script where the bash-completion package loads it:
swagger completion bash > ~/.local/share/bash-completion/completions/swagger

Or let bash run swagger to complete, without a script and without descriptions:
complete -o default -C swagger swagger

Zsh: add this line to ~/.zshrc, after compinit:
source <(swagger completion zsh)

Or write the script as _swagger in a directory of $fpath:
swagger completion zsh > "${fpath[1]}/_swagger"

Fish:
swagger completion fish > ~/.config/fish/completions/swagger.fish

PowerShell: add this line to your profile:
swagger completion powershell | Out-String | Invoke-Expression

Start a new shell for the setup to take effect.

Application Options:
  -q, --quiet                   silence logs
      --log-output=LOG-FILE     redirect logs to file

Help Options:
  -h, --help                    Show this help message

[completion command options]
          --no-descriptions     complete without descriptions

[completion command arguments]
  shell:                        bash, zsh, fish or powershell (default: the shell named by $SHELL)

```

{{% include file="completion_include.md" %}}
