`swagger completion` prints the script that sets up shell completion for `swagger`. See [Shell completion](./cli_helpers.md)
for the setup in each shell.

The script calls `swagger __complete` with the words of the command line, and `swagger` answers with the completions.
The scripts and this protocol come from [cobra](https://github.com/spf13/cobra): they behave as the completion of
other CLI tools built with cobra.

#### Example

```cmd
source <(swagger completion bash)
```
