package main

import (
	"errors"
	"log"
	"sync"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/model"
)

const (
	pollInterval = 5 * time.Minute
	maxInterval  = 15 * time.Minute
)

// poller reads the ONT on its own schedule, so that the number of logins does
// not depend on how often /metrics is scraped.
type poller struct {
	fetch    func() (*model.Ont, error)
	failures int

	mu   sync.Mutex
	last *model.Ont
	err  error
}

func newPoller(fetch func() (*model.Ont, error)) *poller {
	return &poller{
		fetch: fetch,
		err:   errors.New("the ONT has not been read yet"),
	}
}

// poll reads the ONT once and returns how long to wait before the next read.
func (p *poller) poll() time.Duration {
	s, err := p.fetch()

	p.mu.Lock()
	p.last, p.err = s, err
	p.mu.Unlock()

	if err != nil {
		p.failures++
		wait := min(time.Duration(p.failures)*pollInterval, maxInterval)
		log.Printf("could not read the ONT, retrying in %s: %v", wait, err)
		return wait
	}

	p.failures = 0
	return pollInterval
}

func (p *poller) run() {
	for {
		time.Sleep(p.poll())
	}
}

// metrics returns the latest reading, or an error if the latest read failed.
func (p *poller) metrics() ([]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.err != nil {
		return nil, p.err
	}

	return p.last.Strings(), nil
}
