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
	mu     sync.RWMutex
	checks map[string]Check
}

func New() *Checker { return &Checker{checks: map[string]Check{}} }
func (c *Checker) Register(name string, check Check) {
	c.mu.Lock()
	c.checks[name] = check
	c.mu.Unlock()
}
func (c *Checker) Run(ctx context.Context) []Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Status, 0, len(c.checks))
	for name, check := range c.checks {
		start := time.Now()
		e := check(ctx)
		v := Status{Name: name, Healthy: e == nil, Duration: time.Since(start)}
		if e != nil {
			v.Message = e.Error()
		}
		out = append(out, v)
	}
	return out
}
