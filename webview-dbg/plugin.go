package webviewdbg

import (
	"context"
	"log"
	"net/http"
	"os"

	stc "github.com/0xdenny218/stc-go"
	wdbg "github.com/x2v0/webview-dbg"
)

// Component — stc-go плагин для webview-dbg (CDP: DOM, JS, click, type, eval).
// Кубик: github.com/x2v0/webview-dbg (отдельный модуль). Один код — два режима.
// Универсальность: env WEBVIEW_DBG_PID (default: os.Getpid — свой WebView).
func Component() stc.Component {
	return stc.Component{
		Name: "webview-dbg",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				js := wdbg.JS()
				log.Printf("[webview-dbg] JS len=%d, pid=%d", len(js), os.Getpid())
				return func() error { return nil }
			})
			return nil, nil
		},
	}
}

// --- Обёртки над webview-dbg (для ctx / mcp — ui_* tools) ---

// Eval — evaluate JS expression in the WebView of pid.
func Eval(ctx context.Context, pid int, code string) (string, error) {
	return wdbg.Eval(ctx, pid, code)
}

// HTML — document.documentElement.outerHTML.
func HTML(ctx context.Context, pid int) (string, error) {
	return wdbg.HTML(ctx, pid)
}

// Query — querySelectorAll(selector) -> JSON array of outerHTML.
func Query(ctx context.Context, pid int, selector string) (string, error) {
	return wdbg.Query(ctx, pid, selector)
}

// Click — click element (selector).
func Click(ctx context.Context, pid int, selector string) (string, error) {
	return wdbg.Click(ctx, pid, selector)
}

// Type — set selector.value = text + dispatch input event.
func Type(ctx context.Context, pid int, selector, text string) (string, error) {
	return wdbg.Type(ctx, pid, selector, text)
}

// DomTree — JSON of window.__WEBVIEW_DBG__.domTree(depth).
func DomTree(ctx context.Context, pid int, depth int) (string, error) {
	return wdbg.DomTree(ctx, pid, depth)
}

// Handler — /api/devtools/json (webview-dbg Pages через abstract socket).
func Handler(pidFn func() int) http.HandlerFunc {
	return wdbg.Handler(pidFn)
}

// Pages — GET http://127.0.0.1/json через abstract socket @webview_devtools_remote_<pid>.
func Pages(ctx context.Context, pid int) ([]wdbg.Page, error) {
	return wdbg.Pages(ctx, pid)
}

// NormalizeWS — ws://localhost/... -> ws://localhost:9222/...
func NormalizeWS(ws string) string {
	return wdbg.NormalizeWS(ws)
}

// JS — встроенный debug.js (DOM tree, inspect, console.log, fetch, eval).
func JS() string {
	return wdbg.JS()
}
