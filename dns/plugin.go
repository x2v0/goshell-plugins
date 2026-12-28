package dns

import (
	"log"

	stc "github.com/0xdenny218/stc-go"
	goshelldns "github.com/x2v0/goshell/pkg/dns"
)

func Component() stc.Component {
	return stc.Component{
		Name: "dns",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			doh := goshelldns.NewDoH()
			_ = doh
			log.Printf("[dns] DoH ready (1.1.1.1)")
			return func() error { return nil }, nil
		},
	}
}
