package test

import (
	"context"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"

	"github.com/dessinyunyun/go-common/requestctx"
)

const DEFAULT_AUTH_CONTEXT_VALUE = "AUTO GENERATED FROM TEST CONTEXT"

type DefaultTestContext struct {
	context.Context
	mutex *sync.RWMutex

	cancel   context.CancelFunc
	mpatches []*gomonkey.Patches
}

func (c *DefaultTestContext) Setup() {
	if c.Context == nil {
		c.Context, c.cancel = context.WithCancel(context.Background())
		c.Context = requestctx.WithUserID(c.Context, DEFAULT_AUTH_CONTEXT_VALUE)
		c.Context = requestctx.WithRoleIDs(c.Context, []string{DEFAULT_AUTH_CONTEXT_VALUE})
		c.mutex = &sync.RWMutex{}

		c.mpatches = make([]*gomonkey.Patches, 0)
	}
}

func (c *DefaultTestContext) Teardown() {
	c.cancel()
}

func (c *DefaultTestContext) AfterEach(t *testing.T) {
	c.mutex.Lock()
	for _, patch := range c.mpatches {
		patch.Reset()
	}
	c.mpatches = make([]*gomonkey.Patches, 0)
	c.mutex.Unlock()
}

// Register monkey patch, will be unpatch after each test
func (c *DefaultTestContext) RegisterPatch(target interface{}, redirection interface{}) {
	c.mutex.Lock()
	patch := gomonkey.ApplyFunc(target, redirection)
	c.mpatches = append(c.mpatches, patch)
	c.mutex.Unlock()

}
