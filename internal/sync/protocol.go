// Package sync holds the outbox and the push/pull protocol types shared by
// the desktop client and the server (AGENTS.md §8).
package sync

import (
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/money"
)

// Entity names a synced table.
type Entity string

// Synced entities.
const (
	EntityLedgerEntry Entity = "ledger_entry"
	EntityCustomer    Entity = "customer"
	EntityProduct     Entity = "product"
	EntityPerson      Entity = "person"
)

// Valid reports whether e is a known entity.
func (e Entity) Valid() bool {
	switch e {
	case EntityLedgerEntry, EntityCustomer, EntityProduct, EntityPerson:
		return true
	}
	return false
}

// Op is what an outbox operation does. Ledger entries are only ever
// inserted; customers and products are upserted (last write wins).
type Op string

// Operations.
const (
	OpInsert Op = "insert"
	OpUpsert Op = "upsert"
)

// Valid reports whether o is a known operation.
func (o Op) Valid() bool { return o == OpInsert || o == OpUpsert }

// LedgerEntryPayload is a ledger entry as it travels to the server. Amounts
// are integer paise and times are RFC 3339 UTC.
type LedgerEntryPayload struct {
	ID              ids.EntryID    `json:"id"`
	StoreID         ids.StoreID    `json:"store_id"`
	CustomerID      ids.CustomerID `json:"customer_id"`
	Kind            ledger.Kind    `json:"kind"`
	Direction       int8           `json:"direction"`
	AmountPaise     money.Paise    `json:"amount_paise"`
	ReversesEntryID *ids.EntryID   `json:"reverses_entry_id,omitempty"`
	Note            string         `json:"note"`
	CreatedAt       string         `json:"created_at"`
	CreatedBy       ids.PersonID   `json:"created_by"`
	DeviceID        ids.DeviceID   `json:"device_id"`
}

// TimeLayout is how times travel in payloads: RFC 3339 in UTC with
// nanoseconds, fixed width so the strings sort in time order.
const TimeLayout = "2006-01-02T15:04:05.000000000Z"

// PayloadFromEntry converts a validated ledger entry into its wire form.
func PayloadFromEntry(e ledger.Entry) LedgerEntryPayload {
	p := LedgerEntryPayload{
		ID:          e.ID,
		StoreID:     e.StoreID,
		CustomerID:  e.CustomerID,
		Kind:        e.Kind,
		Direction:   int8(e.Direction),
		AmountPaise: e.Amount,
		Note:        e.Note,
		CreatedAt:   e.CreatedAt.UTC().Format(TimeLayout),
		CreatedBy:   e.CreatedBy,
		DeviceID:    e.DeviceID,
	}
	if !e.ReversesEntryID.IsZero() {
		r := e.ReversesEntryID
		p.ReversesEntryID = &r
	}
	return p
}
