package mcp

import (
	"log"
	"os"

	stc "github.com/0xdenny218/stc-go"
	goshellmcp "github.com/x2v0/goshell/pkg/mcp"
)

// Component — stc-go плагин для MCP (ядро goshell/pkg/mcp).
// Tools — плагины (Register) — не в этом плагине (deepsick — свой register*).
// Универсальность: opts — параметр (mcp.Options); name — env MCP_NAME (default "goshell").
func Component(opts goshellmcp.Options) stc.Component {
	return stc.Component{
		Name: "mcp",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				name := os.Getenv("MCP_NAME")
				if name == "" {
					name = "goshell"
				}
				m := goshellmcp.New(opts, name)
				if _, err := ctx.Provide(stc.UntypedKey("mcp"), m); err != nil {
					log.Printf("[mcp] provide: %v", err)
				}
				log.Printf("[mcp] started (name=%s, version=%s, tools=%d)", name, opts.Version, len(m.Tools()))
				return func() error { _ = m; return nil }
			})
			return nil, nil
		},
	}
}

// Реэкспорт из goshell/pkg/mcp — единая точка входа (плагин).
type MCP = goshellmcp.MCP
type Options = goshellmcp.Options
type Tool = goshellmcp.Tool
type ToolSpec = goshellmcp.ToolSpec
type ToolResult = goshellmcp.ToolResult
