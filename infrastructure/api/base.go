// Package api provides HTTP adapters implementing each domain repository interface.
package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/infrastructure/auth"
	"github.com/iamkanishka/currencycloud-client-go/infrastructure/config"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// base is the shared foundation embedded by every API adapter.
type base struct {
	t    *httpinfra.Transport
	sess *auth.Session
	cfg  *config.Config
	obo  string
}

// NewBase constructs a base adapter value.
func NewBase(t *httpinfra.Transport, s *auth.Session, cfg *config.Config, obo string) base {
	return base{t: t, sess: s, cfg: cfg, obo: obo}
}

func (b *base) token(ctx context.Context) (string, error) { return b.sess.Token(ctx) }

func (b *base) injectOBO(params url.Values) url.Values {
	if b.obo == "" {
		return params
	}
	if params == nil {
		params = url.Values{}
	}
	if params.Get("on_behalf_of") == "" {
		params.Set("on_behalf_of", b.obo)
	}
	return params
}

func (b *base) get(ctx context.Context, path string, params url.Values, out interface{}) error {
	return auth.WithRetry(ctx, b.cfg, b.sess, func() error {
		tok, err := b.token(ctx)
		if err != nil {
			return err
		}
		return b.t.Get(ctx, path, tok, b.injectOBO(params), out)
	})
}

func (b *base) post(ctx context.Context, path string, params url.Values, out interface{}) error {
	return auth.WithRetry(ctx, b.cfg, b.sess, func() error {
		tok, err := b.token(ctx)
		if err != nil {
			return err
		}
		return b.t.Post(ctx, path, tok, b.injectOBO(params), out)
	})
}
