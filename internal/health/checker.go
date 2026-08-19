package health

import (
	"context"
	"sync"
	"time"
)

type Check func(context.Context) error
type Status struct {
	Name     string        `json:"name"`
	Healthy  bool          `json:"healthy"`
	Message  string        `json:"message,omitempty"`
	Duration time.Duration `json:"duration"`
}
type Checker struct {
	mu       sync.RWMutex
	checks   map[string]Check
	runCtx   context.Context
	previous []Status
}

func New() *Checker { return &Checker{checks: map[string]Check{}} }
func (c *Checker) Register(name string, check Check) {
	c.mu.Lock()
	c.checks[name] = check
	c.mu.Unlock()
}

func (c *Checker) contextForRun(ctx context.Context) context.Context {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.runCtx == nil {
		c.runCtx = ctx
	}
	return c.runCtx
}

func (c *Checker) Run(ctx context.Context) []Status {
	ctx = c.contextForRun(ctx)
	c.mu.RLock()
	defer c.mu.RUnlock()
	if ctx.Err() != nil && len(c.previous) > 0 {
		return append([]Status(nil), c.previous...)
	}
	out := make([]Status, 0, len(c.checks))
	for name, check := range c.checks {
		start := time.Now()
		e := check(ctx)
		v := Status{Name: name, Healthy: e == nil, Duration: time.Since(start)}
		if e != nil {
			v.Name = "dependency"
			v.Message = "unavailable"
		}
		out = append(out, v)
	}
	c.previous = append(c.previous[:0], out...)
	return out
}
