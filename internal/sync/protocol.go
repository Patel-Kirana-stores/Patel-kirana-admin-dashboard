// Package sync holds the outbox and the push/pull protocol types shared by
// the desktop client and the server (AGENTS.md §8).
package sync

import (
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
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
	EntityCategory    Entity = "category"
)

// Valid reports whether e is a known entity.
func (e Entity) Valid() bool {
	switch e {
	case EntityLedgerEntry, EntityCustomer, EntityProduct, EntityPerson, EntityCategory:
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
	PaymentMethod   ledger.Method  `json:"payment_method,omitempty"`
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

		PaymentMethod: e.Method,
		CreatedAt:     e.CreatedAt.UTC().Format(TimeLayout),
		CreatedBy:     e.CreatedBy,
		DeviceID:      e.DeviceID,
	}
	if !e.ReversesEntryID.IsZero() {
		r := e.ReversesEntryID
		p.ReversesEntryID = &r
	}
	return p
}

// ProductPayload is a product as it travels to the server, upserted with
// last-write-wins. A save that changed a price carries that price change,
// which the server keeps even when the product write loses (AGENTS.md §8.3).
type ProductPayload struct {
	ID             ids.ProductID       `json:"id"`
	StoreID        ids.StoreID         `json:"store_id"`
	Name           string              `json:"name"`
	NameMr         string              `json:"name_mr"`
	Brand          string              `json:"brand"`
	Size           string              `json:"size"`
	Category       string              `json:"category"`
	Supplier       string              `json:"supplier"`
	Aliases        []string            `json:"aliases"`
	SellingPaise   money.Paise         `json:"selling_paise"`
	MRPPaise       *money.Paise        `json:"mrp_paise"`
	PurchasePaise  *money.Paise        `json:"purchase_paise"`
	Active         bool                `json:"active"`
	PriceCheckedAt string              `json:"price_checked_at"`
	CreatedAt      string              `json:"created_at"`
	UpdatedAt      string              `json:"updated_at"`
	UpdatedBy      ids.PersonID        `json:"updated_by"`
	DeviceID       ids.DeviceID        `json:"device_id"`
	PriceChange    *PriceChangePayload `json:"price_change,omitempty"`
}

// PriceChangePayload is one price history row. Old prices are null for a
// new product, and MRPs are null when not known.
type PriceChangePayload struct {
	ID              ids.PriceChangeID `json:"id"`
	OldSellingPaise *money.Paise      `json:"old_selling_paise"`
	NewSellingPaise money.Paise       `json:"new_selling_paise"`
	OldMRPPaise     *money.Paise      `json:"old_mrp_paise"`
	NewMRPPaise     *money.Paise      `json:"new_mrp_paise"`
	Source          catalog.Source    `json:"source"`
	ChangedBy       ids.PersonID      `json:"changed_by"`
	ChangedAt       string            `json:"changed_at"`
}

// PayloadFromChange converts a catalogue change into its wire form.
func PayloadFromChange(c *catalog.Change) ProductPayload {
	p := &c.Product
	out := ProductPayload{
		ID: p.ID, StoreID: p.StoreID,
		Name: p.Name, NameMr: p.NameMr, Brand: p.Brand, Size: p.Size, Category: p.Category, Supplier: p.Supplier,
		Aliases:      append([]string{}, p.Aliases...),
		SellingPaise: p.Selling, MRPPaise: optPaise(p.MRP), PurchasePaise: optPaise(p.Purchase),
		Active:         p.Active,
		PriceCheckedAt: p.PriceCheckedAt.UTC().Format(TimeLayout),
		CreatedAt:      p.CreatedAt.UTC().Format(TimeLayout),
		UpdatedAt:      p.UpdatedAt.UTC().Format(TimeLayout),
		UpdatedBy:      p.UpdatedBy,
		DeviceID:       c.Device,
	}
	if pc := c.Price; pc != nil {
		out.PriceChange = &PriceChangePayload{
			ID:              pc.ID,
			OldSellingPaise: optPaise(pc.OldSelling), NewSellingPaise: pc.NewSelling,
			OldMRPPaise: optPaise(pc.OldMRP), NewMRPPaise: optPaise(pc.NewMRP),
			Source: pc.Source, ChangedBy: pc.ChangedBy,
			ChangedAt: pc.ChangedAt.UTC().Format(TimeLayout),
		}
	}
	return out
}

// optPaise turns the catalogue's "zero means unknown" into JSON null.
func optPaise(p money.Paise) *money.Paise {
	if p == 0 {
		return nil
	}
	return &p
}

// CustomerPayload is a customer as it travels to the server, upserted with
// last-write-wins.
type CustomerPayload struct {
	ID               ids.CustomerID `json:"id"`
	StoreID          ids.StoreID    `json:"store_id"`
	Name             string         `json:"name"`
	Phone            string         `json:"phone"`
	Note             string         `json:"note"`
	CreditLimitPaise *money.Paise   `json:"credit_limit_paise"`
	Active           bool           `json:"active"`
	CreatedAt        string         `json:"created_at"`
	UpdatedAt        string         `json:"updated_at"`
	UpdatedBy        ids.PersonID   `json:"updated_by"`
	DeviceID         ids.DeviceID   `json:"device_id"`
}

// PayloadFromCustomer converts a customer change into its wire form.
func PayloadFromCustomer(c *customers.Change) CustomerPayload {
	x := &c.Customer
	return CustomerPayload{
		ID: x.ID, StoreID: x.StoreID, Name: x.Name, Phone: x.Phone, Note: x.Note,
		CreditLimitPaise: optPaise(x.CreditLimit), Active: x.Active,
		CreatedAt: x.CreatedAt.UTC().Format(TimeLayout), UpdatedAt: x.UpdatedAt.UTC().Format(TimeLayout),
		UpdatedBy: c.By, DeviceID: c.Device,
	}
}

// PersonPayload is an owner or helper as they travel to the server. The PIN
// hash stays on the laptop: how other devices unlock is decided with the
// cloud account (M3).
type PersonPayload struct {
	ID        ids.PersonID `json:"id"`
	StoreID   ids.StoreID  `json:"store_id"`
	Name      string       `json:"name"`
	Role      auth.Role    `json:"role"`
	Active    bool         `json:"active"`
	CreatedAt string       `json:"created_at"`
	UpdatedAt string       `json:"updated_at"`
	DeviceID  ids.DeviceID `json:"device_id"`
}

// PayloadFromPerson converts a person change into its wire form.
func PayloadFromPerson(c *auth.PersonChange) PersonPayload {
	p := &c.Person
	return PersonPayload{
		ID: p.ID, StoreID: p.StoreID, Name: p.Name, Role: p.Role, Active: p.Active,
		CreatedAt: p.CreatedAt.UTC().Format(TimeLayout), UpdatedAt: p.UpdatedAt.UTC().Format(TimeLayout),
		DeviceID: c.Device,
	}
}

// CategoryPayload is one of the owner's categories as it travels to the
// server, upserted with last-write-wins. A deleted category is inactive.
type CategoryPayload struct {
	ID        ids.CategoryID  `json:"id"`
	StoreID   ids.StoreID     `json:"store_id"`
	ParentID  *ids.CategoryID `json:"parent_id"`
	Name      string          `json:"name"`
	NameMr    string          `json:"name_mr"`
	Active    bool            `json:"active"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
	UpdatedBy ids.PersonID    `json:"updated_by"`
	DeviceID  ids.DeviceID    `json:"device_id"`
}

// PayloadFromCategory converts a category change into its wire form.
func PayloadFromCategory(c *catalog.CategoryChange) CategoryPayload {
	x := &c.Category
	out := CategoryPayload{
		ID: x.ID, StoreID: x.StoreID, Name: x.Name, NameMr: x.NameMr, Active: x.Active,
		CreatedAt: x.CreatedAt.UTC().Format(TimeLayout), UpdatedAt: x.UpdatedAt.UTC().Format(TimeLayout),
		UpdatedBy: x.UpdatedBy, DeviceID: c.Device,
	}
	if !x.Parent.IsZero() {
		parent := x.Parent
		out.ParentID = &parent
	}
	return out
}
