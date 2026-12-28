package fs

import (
	"log"
	"os"

	stc "github.com/0xdenny218/stc-go"
	goshellfs "github.com/x2v0/goshell/pkg/repository/fs"
)

func Component() stc.Component {
	return stc.Component{
		Name: "fs",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				root := os.Getenv("FS_ROOT")
				if root == "" {
					root = "content"
				}
				f, err := goshellfs.NewFS(root)
				if err != nil {
					log.Printf("[fs] init: %v", err)
					return nil
				}
				log.Printf("[fs] started, root=%s", root)
				return func() error { return f.Close() }
			})
			return nil, nil
		},
	}
}
