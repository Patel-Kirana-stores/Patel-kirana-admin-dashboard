// Package ids defines the typed UUIDv7 identifiers shared by the domain
// packages, so a customer ID can never be passed where an entry ID belongs.
package ids

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// ID is a UUID tagged with the kind of thing it identifies. Each kind is a
// distinct type: ID[customer] and ID[entry] don't convert implicitly.
type ID[K any] uuid.UUID

type (
	store    struct{}
	person   struct{}
	device   struct{}
	customer struct{}
	entry    struct{}
	product  struct{}
	price    struct{}
	op       struct{}
	audit    struct{}
	category struct{}
	opened   struct{}
)

// Identifier types used across the app.
type (
	// StoreID identifies a store (the data model is multi-store-ready).
	StoreID = ID[store]
	// PersonID identifies an owner or helper.
	PersonID = ID[person]
	// DeviceID identifies a registered laptop or phone.
	DeviceID = ID[device]
	// CustomerID identifies a khata customer.
	CustomerID = ID[customer]
	// EntryID identifies a ledger entry.
	EntryID = ID[entry]
	// ProductID identifies a catalogue product.
	ProductID = ID[product]
	// PriceChangeID identifies one row of a product's price history.
	PriceChangeID = ID[price]
	// OpID identifies one outbox operation.
	OpID = ID[op]
	// AuditID identifies one audit log row.
	AuditID = ID[audit]
	// CategoryID identifies one of the owner's product categories.
	CategoryID = ID[category]
	// OpenedID identifies one WhatsApp message opened from this laptop.
	OpenedID = ID[opened]
)

// ErrInvalid is returned when a string isn't a canonical UUID.
var ErrInvalid = errors.New("ids: not a valid UUID")

// New returns a fresh time-ordered UUIDv7, created on this device:
// ids.New[ids.EntryID]().
func New[T ~[16]byte]() (T, error) {
	u, err := uuid.NewV7()
	if err != nil {
		return T{}, fmt.Errorf("new uuid v7: %w", err)
	}
	return T(u), nil
}

// Parse reads the canonical 36-character form ("xxxxxxxx-xxxx-..."):
// ids.Parse[ids.CustomerID](s).
func Parse[T ~[16]byte](s string) (T, error) {
	if len(s) != 36 {
		return T{}, ErrInvalid
	}
	u, err := uuid.Parse(s)
	if err != nil {
		return T{}, ErrInvalid
	}
	return T(u), nil
}

// String returns the canonical lowercase form.
func (id ID[K]) String() string { return uuid.UUID(id).String() }

// IsZero reports whether id is the all-zero UUID, which is never valid.
func (id ID[K]) IsZero() bool { return id == ID[K]{} }

// MarshalText encodes id as its canonical string, so JSON carries strings.
func (id ID[K]) MarshalText() ([]byte, error) { return []byte(id.String()), nil }

// UnmarshalText parses the canonical string form.
func (id *ID[K]) UnmarshalText(b []byte) error {
	v, err := Parse[ID[K]](string(b))
	if err != nil {
		return err
	}
	*id = v
	return nil
}
