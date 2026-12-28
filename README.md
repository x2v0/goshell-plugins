# goshell-plugins

**Внешние `stc-go` плагины для goshell** (LEGO-кубики → runtime).

Правило: плагин **использует `import` кубика** `github.com/x2v0/goshell/pkg/<name>` — не переписывает логику.

## Плагины

| Плагин | Кубик (`goshell/pkg`) | Что даёт |
|---|---|---|
| `mesh` | `pkg/mesh` (`ygg`) | Yggdrasil-нод |
| `android` | `pkg/android-api` | 71 метод (JSON-RPC) |
| `dns` | `pkg/dns` | DoH (1.1.1.1) |
| `github` | `pkg/repository/github` | GitHub Repository |
| `fs` | `pkg/repository/fs` | локальная ФС |
| `events` | `pkg/events` | `Bus` (in-process) |

## Использование (deepsick — оркестратор)

```go
import (
    "github.com/x2v0/goshell-plugins/mesh"
    "github.com/x2v0/goshell-plugins/android"
    "github.com/x2v0/goshell-plugins/dns"
    "github.com/x2v0/goshell-plugins/github"
    "github.com/x2v0/goshell-plugins/fs"
    "github.com/x2v0/goshell-plugins/events"
)

root.Load(mesh.Component())
root.Load(android.Component())
root.Load(dns.Component())
root.Load(github.Component())
root.Load(fs.Component())
root.Load(events.Component())
```

## Сборка

```bash
go mod tidy
go build ./...
```
