package mesh

import (
	"fmt"
	"log"

	stc "github.com/0xdenny218/stc-go"
	"github.com/x2v0/goshell/pkg/mesh"
)

func Component() stc.Component {
	return stc.Component{
		Name: "mesh",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				n, err := mesh.Init()
				if err != nil {
					log.Printf("[mesh] init: %v", err)
					return nil
				}
				log.Printf("[mesh] started, address=%v", n.Status()["address"])
				return func() error { return mesh.Close() }
			})
			return nil, nil
		},
	}
}

var _ = fmt.Sprintf
