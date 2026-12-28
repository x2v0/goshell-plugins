# goshell-plugins

**Внешние `stc-go` плагины для goshell** (LEGO-кубики → runtime).

Правило: плагин **использует `import` кубика** `github.com/x2v0/goshell/pkg/<name>` — не переписывает логику.

## Плагины (9)

| Плагин | Кубик / модуль | Build tag | Что даёт |
|---|---|---|---|
| `mesh` | `pkg/mesh` (`ygg`) | — | Yggdrasil-нод |
| `android` | `pkg/android-api` | — | 71 метод (JSON-RPC) |
| `dns` | `pkg/dns` | — | DoH (1.1.1.1) |
| `github` | `pkg/repository/github` | — | GitHub Repository |
| `fs` | `pkg/repository/fs` | — | локальная ФС |
| `events` | `pkg/events` | — | `Bus` (in-process) |
| `safblob` | `pkg/repository/safblob` | `//go:build rw` | SAF (Unix-сокет, IPC v1) |
| `webview-dbg` | `github.com/x2v0/webview-dbg` | — | CDP: `Eval`/`HTML`/`Query`/`Click`/`Type`/`DomTree` + `Handler`/`Pages`/`NormalizeWS`/`JS` |
| `mcp` | `pkg/mcp` | — | ядро MCP (`New`/`Register`/`Handle`) + `ctx.Provide("mcp", m)` — tools — плагины (`Register`) |

## Использование (deepsick — оркестратор)

```go
import (
    "github.com/x2v0/goshell-plugins/mesh"
    "github.com/x2v0/goshell-plugins/android"
    "github.com/x2v0/goshell-plugins/dns"
    "github.com/x2v0/goshell-plugins/github"
    "github.com/x2v0/goshell-plugins/fs"
    "github.com/x2v0/goshell-plugins/events"
    "github.com/x2v0/goshell-plugins/safblob"
    webviewdbg "github.com/x2v0/goshell-plugins/webview-dbg"
    "github.com/x2v0/goshell-plugins/mcp"
)

root.Load(mesh.Component())
root.Load(android.Component())
root.Load(dns.Component())
root.Load(github.Component())
root.Load(fs.Component())
root.Load(events.Component())
root.Load(safblob.Component())
root.Load(webviewdbg.Component())
root.Load(mcp.Component(opts))  // opts mcp.Options
```

## Сборка

```bash
go mod tidy
go build ./...
go build -tags rw ./...
```
