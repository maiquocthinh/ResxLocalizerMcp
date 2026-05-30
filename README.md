# ResxLocalizerMcp

Go port of the original C# MCP server for `.resx` localization workflows.
Exposes 4 tools over stdio for AI agents to manage resource files.

## Tools

| Tool | Purpose |
|------|---------|
| `resx_find_by_value` | Search `.resx` files by value (exact, case-insensitive, whitespace-normalized) |
| `resx_allocate_keys` | Allocate sequential `TrL-####` keys, skipping existing ones |
| `resx_upsert_entries_preserve_format` | Add/update entries while preserving file BOM, newlines, and block formatting |
| `resx_regenerate_designer` | Regenerate `Designer.cs` from `.resx` with merge support (preserves existing style) |

## Designer formatting

`resx_regenerate_designer` supports both server defaults and per-call overrides:

- Explicit tool parameter → env var → built-in fallback (`preserve`)
- Env vars: `RESXLOCALIZER_DEFAULT_NEWLINE`, `RESXLOCALIZER_DEFAULT_BOM`
- Modes: `preserve`, `crlf`, `lf`, `environment` (newline) / `preserve`, `withBom`, `withoutBom` (BOM)

When an existing `.designer.cs` file matches the generated class structure, the tool merges only the property blocks instead of rewriting the whole file.

## Run

```json
{
  "mcpServers": {
    "ResxLocalizerMcp": {
      "type": "stdio",
      "command": "D:/Workspace/Tools/ResxLocalizerMcp/resxlocalizer.exe"
    }
  }
}
```

## Build

```powershell
go build -o resxlocalizer.exe .
```
