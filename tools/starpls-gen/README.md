# starpls-gen

Converts Maestro's Starlark module documentation (JSON) into a protobuf-encoded builtins file that starpls can consume via the `--custom_builtins` flag.

## Prerequisites

- Go 1.24+
- Access to a Maestro repo (to generate the JSON docs)

## Usage

### 1. Generate JSON docs from Maestro

In the Maestro repo, run the docs command to export module documentation:

```bash
go run ./src/maestro/cmd/docs -out docs.json
```

This produces a JSON file containing all Starlark module definitions (functions, parameters, return types, constants).

### 2. Convert to protobuf

```bash
cd tools/starpls-gen
go run . -input /path/to/docs.json -output builtins.pb
```

#### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-input` | stdin | Input JSON file path |
| `-output` | stdout | Output .pb file path |
| `-modules` | all | Comma-separated list of modules to include |

#### Filter specific modules

```bash
go run . -input docs.json -output builtins.pb -modules "command,history,ssh,noderegistry"
```

### 3. Configure starpls

#### VS Code (via Bazel extension)

In `.vscode/settings.json`:

```json
{
    "bazel.lsp.command": "/path/to/starpls",
    "bazel.lsp.args": [
        "server",
        "--custom_builtins", "/path/to/builtins.pb"
    ]
}
```

#### Neovim

```lua
require('lspconfig').starpls.setup {
    cmd = {
        '/path/to/starpls', 'server',
        '--custom_builtins', '/path/to/builtins.pb',
    },
}
```

### 4. Verify

After reloading your editor, check the LSP output for:

```
loaded custom builtins from "/path/to/builtins.pb"
```

Maestro modules like `command`, `history`, `ssh` should now have completions, hover docs, and diagnostics.

## How it works

The tool maps Maestro's module structure to starpls's `builtin.proto` schema:

| Maestro concept | Proto representation |
|---|---|
| Named module (e.g. `command`) | `Type` with methods as fields + global `Value` referencing the type |
| Module function | `Value` with `Callable` (params, return type) |
| Module constant | `Value` with type string (no callable) |
| Return type (e.g. `command.ExecuteCommandResult`) | Separate `Type` entry with attributes as fields |
| Global function (no module name) | `Value` directly in `Builtins.global[]` |

The protobuf is encoded using `protowire` directly (no protoc code generation required).

## Testing

```bash
go test -v ./...
```
