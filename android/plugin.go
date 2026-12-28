package android

import (
	"context"
	"log"

	stc "github.com/0xdenny218/stc-go"
	androidapi "github.com/x2v0/goshell/pkg/android-api"
)

func Component() stc.Component {
	return stc.Component{
		Name: "android-api",
		Apply: func(ctx *stc.Context) (stc.Inverse, error) {
			api := androidapi.New()
			api.Start(context.Background())
			log.Printf("[android-api] started (methods=%d)", len(androidapi.Methods()))
			return func() error { return nil }, nil
		},
	}
}
