package pool

import (
	"load-balancer/internal/backend"
	"sync"
)

type ServerPool struct {
	Backends     []*backend.Backend
	CurrentIndex int
	mux          sync.Mutex
}

func (sp *ServerPool) Lock() {
	sp.mux.Lock()
}

func (sp *ServerPool) Unlock() {
	sp.mux.Unlock()
}
