package events

import (
	"log"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/pkg/events"
)

// Component — stc-go плагин для Bus (events). Кубик: goshell/pkg/events.
// Один код — два режима: кубик (compile-time, goshell) + плагин (runtime, deepsick).
func Component() stc.Component {
	return stc.Component{
		Name: "events",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				bus := events.NewBus(100)
				log.Printf("[events] started (ring=100)")
				return func() error { _ = bus; return nil }
			})
			return nil, nil
		},
	}
}
