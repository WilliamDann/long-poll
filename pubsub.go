package main

import "sync"

type PubSub struct {
	channels []chan struct{}
	lock     *sync.RWMutex
}

func NewPubSub() *PubSub {
	return &PubSub{
		channels: make([]chan struct{}, 0),
		lock:     new(sync.RWMutex),
	}
}

// watch event
func (p *PubSub) Sub() (<-chan struct{}, func()) {
	p.lock.Lock()
	defer p.lock.Unlock()

	ch := make(chan struct{}, 1)
	p.channels = append(p.channels, ch)

	return ch, func() {
		p.lock.Lock()
		defer p.lock.Unlock()

		for i, channel := range p.channels {
			if channel == ch {
				p.channels = append(p.channels[:i], p.channels[i+1:]...)
				close(ch)
				return
			}
		}
	}
}

// publish event
func (p *PubSub) Pub() {
	p.lock.RLock()
	defer p.lock.RUnlock()

	for _, channel := range p.channels {
		select {
		case channel <- struct{}{}:
		default:
			// if there's already a signal, no work needed
		}
	}
}
