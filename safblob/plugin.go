//go:build rw

package safblob

import (
	"context"
	"log"
	"os"

	stc "github.com/0xdenny218/stc-go"
	goshellsaf "github.com/x2v0/goshell/pkg/repository/safblob"
)

// Component — stc-go плагин для SAF (Unix-сокет, IPC v1). Кубик: goshell/pkg/repository/safblob.
// Универсальность: env SAF_URL (safblob://app/<tree>); если не задан — skip (как github).
func Component() stc.Component {
	return stc.Component{
		Name: "safblob",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				url := os.Getenv("SAF_URL")
				if url == "" {
					log.Printf("[safblob] skipped: SAF_URL not set")
					return nil
				}
				repo, err := goshellsaf.New(context.Background(), url)
				if err != nil {
					log.Printf("[safblob] init: %v", err)
					return nil
				}
				log.Printf("[safblob] started, url=%s", url)
				return func() error { return repo.Close() }
			})
			return nil, nil
		},
	}
}
