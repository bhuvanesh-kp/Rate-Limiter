package strategy

import "load-balancer/internal/backend"

const RoundRobinType string = "round-robin"

type Strategy interface {
	Next() *backend.Backend
}
