### Options

[Common options](./reference/codegen_options)

Client options:

* `--with-auth`: write `{name}_auth.go` in the client package. You set the credentials once, and each operation sends
  those that its `security` requires. The signatures of the operations do not change.
  See [Set the credentials once](../use-cases/codegen/client/client.md#set-the-credentials-once).

### Example

A complete commented example is presented [on the examples doc site][client-example].

[client-example]: https://goswagger.io/examples/guides/clients-and-cli/generated-client/
