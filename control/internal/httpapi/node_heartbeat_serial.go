package httpapi

import (
	"sync"

	"github.com/google/uuid"
)

type nodeHeartbeatGate struct {
	mu      sync.Mutex
	cond    *sync.Cond
	next    uint64
	serving uint64
}

var nodeHeartbeatGates sync.Map

func nodeHeartbeatGateFor(id uuid.UUID) *nodeHeartbeatGate {
	key := id.String()
	v, _ := nodeHeartbeatGates.LoadOrStore(key, func() *nodeHeartbeatGate {
		g := &nodeHeartbeatGate{}
		g.cond = sync.NewCond(&g.mu)
		return g
	}())
	return v.(*nodeHeartbeatGate)
}

func (g *nodeHeartbeatGate) acquire() (ticket uint64) {
	g.mu.Lock()
	ticket = g.next
	g.next++
	for g.serving != ticket {
		g.cond.Wait()
	}
	return ticket
}

func (g *nodeHeartbeatGate) shouldSkip(ticket uint64) bool {
	return g.next > ticket+1
}

func (g *nodeHeartbeatGate) release() {
	g.serving++
	g.cond.Broadcast()
	g.mu.Unlock()
}

// NodeHeartbeatTestAfterLock runs after the per-node queue lock is acquired (tests only).
var NodeHeartbeatTestAfterLock func(nodeID uuid.UUID)

// NodeHeartbeatTestBeforeWrite runs before persisting heartbeat columns (tests only).
var NodeHeartbeatTestBeforeWrite func(nodeID uuid.UUID)
