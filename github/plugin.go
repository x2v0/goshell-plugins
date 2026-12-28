package github

import (
	"log"
	"os"

	stc "github.com/0xdenny218/stc-go"
	goshellgh "github.com/x2v0/goshell/pkg/repository/github"
)

func Component() stc.Component {
	return stc.Component{
		Name: "github",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			ctx.Effect(func() stc.Inverse {
				url := os.Getenv("GITHUB_URL")
				if url == "" {
					log.Printf("[github] skipped: GITHUB_URL not set")
					return nil
				}
				gh, err := goshellgh.New(url)
				if err != nil {
					log.Printf("[github] init: %v", err)
					return nil
				}
				log.Printf("[github] started, url=%s", url)
				return func() error { return gh.Close() }
			})
			return nil, nil
		},
	}
}
