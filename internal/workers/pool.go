package workers

import (
	"context"
	"sync"
)

type Job func(context.Context) error
type Pool struct {
	jobs    chan Job
	workers int
	wg      sync.WaitGroup
}

func New(n, queue int) *Pool {
	if n < 1 {
		n = 1
	}
	if queue < 1 {
		queue = n * 2
	}
	return &Pool{jobs: make(chan Job, queue), workers: n}
}
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j := <-p.jobs:
					if j != nil {
						_ = j(ctx)
					}
				}
			}
		}()
	}
}
func (p *Pool) Submit(j Job) bool {
	select {
	case p.jobs <- j:
		return true
	default:
		return false
	}
}
func (p *Pool) Wait() { p.wg.Wait() }
