package sync

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// MaxBatch is the most operations pushed at once (AGENTS.md §8.1).
const MaxBatch = 200

// PendingOp is one outbox row on its way to the cloud.
type PendingOp struct {
	ID       ids.OpID
	Entity   Entity
	EntityID string
	Op       Op
	Payload  json.RawMessage
}

// Ack is the cloud's answer for one operation. A non-empty Problem means the
// cloud refused it: the row stays in the outbox, visible to the owner, and
// is never dropped (AGENTS.md §8.1).
type Ack struct {
	ID         ids.OpID
	Entity     Entity
	EntityID   string
	Seq        int64 // ledger entries only
	ReceivedAt time.Time
	Problem    string
}

// Outbox is the laptop's side of a push.
type Outbox interface {
	// Pending returns up to limit unsent operations in creation order.
	Pending(ctx context.Context, limit int) ([]PendingOp, error)
	// Acknowledge records the cloud's answers in one transaction.
	Acknowledge(ctx context.Context, acks []Ack, now time.Time) error
}

// Cloud receives pushes.
type Cloud interface {
	Push(ctx context.Context, ops []PendingOp) ([]Ack, error)
}

// ErrNoCloud means cloud sync isn't set up on this laptop.
var ErrNoCloud = errors.New("sync: cloud not set up")

// ErrShortAck means the cloud answered fewer operations than it was sent.
var ErrShortAck = errors.New("sync: cloud answered the wrong operations")
