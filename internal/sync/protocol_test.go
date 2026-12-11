package sync

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestEntityAndOp_Valid(t *testing.T) {
	t.Parallel()
	for _, e := range []Entity{EntityLedgerEntry, EntityCustomer, EntityProduct, EntityPerson} {
		if !e.Valid() {
			t.Errorf("%q should be valid", e)
		}
	}
	for _, e := range []Entity{"", "ledger", "LEDGER_ENTRY"} {
		if e.Valid() {
			t.Errorf("%q should be invalid", e)
		}
	}
	for o, want := range map[Op]bool{OpInsert: true, OpUpsert: true, "delete": false, "": false} {
		if o.Valid() != want {
			t.Errorf("Op(%q).Valid() = %v", o, !want)
		}
	}
}

func TestPayloadFromEntry(t *testing.T) {
	t.Parallel()
	ist := time.FixedZone("IST", 5*3600+1800)
	base := ledger.Entry{
		ID:         testutil.ID[ids.EntryID](1),
		StoreID:    testutil.ID[ids.StoreID](1),
		CustomerID: testutil.ID[ids.CustomerID](1),
		Kind:       ledger.KindUdhaar,
		Direction:  ledger.Increase,
		Amount:     11050,
		Note:       "2 kg atta",
		CreatedAt:  time.Date(2026, 12, 11, 10, 42, 0, 5, ist),
		CreatedBy:  testutil.ID[ids.PersonID](1),
		DeviceID:   testutil.ID[ids.DeviceID](1),
	}
	b, err := json.Marshal(PayloadFromEntry(base))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		`"amount_paise":11050`, `"direction":1`, `"kind":"udhaar"`,
		`"created_at":"2026-12-11T05:12:00.000000005Z"`,
		`"id":"00000000-0000-7000-8000-000000000001"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("payload %s lacks %s", s, want)
		}
	}
	if strings.Contains(s, "reverses_entry_id") {
		t.Errorf("non-reversal payload has reverses_entry_id: %s", s)
	}

	rev := base
	rev.ID, rev.Kind, rev.Direction, rev.ReversesEntryID = testutil.ID[ids.EntryID](2), ledger.KindReversal, ledger.Decrease, base.ID
	p := PayloadFromEntry(rev)
	if p.ReversesEntryID == nil || *p.ReversesEntryID != base.ID || p.Direction != -1 {
		t.Fatalf("reversal payload = %+v", p)
	}
}

func TestPayloadFromChange(t *testing.T) {
	t.Parallel()
	ist := time.FixedZone("IST", 5*3600+1800)
	p := catalog.Product{
		ID: testutil.ID[ids.ProductID](1), StoreID: testutil.ID[ids.StoreID](1),
		Name: "Tata Salt", Brand: "Tata", Size: "1 kg", Aliases: []string{"नमक"},
		Selling: 2800, MRP: 3000, Active: true,
		PriceCheckedAt: testutil.T0.In(ist), CreatedAt: testutil.T0, UpdatedAt: testutil.T0,
		UpdatedBy: testutil.ID[ids.PersonID](1),
	}
	ch := catalog.Change{Product: p, Device: testutil.ID[ids.DeviceID](1), Price: &catalog.PriceChange{
		ID: testutil.ID[ids.PriceChangeID](1), NewSelling: 2800, NewMRP: 3000,
		Source: catalog.SourceManual, ChangedBy: p.UpdatedBy, ChangedAt: testutil.T0,
	}}
	b, err := json.Marshal(PayloadFromChange(&ch))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		`"selling_paise":2800`, `"mrp_paise":3000`, `"purchase_paise":null`, `"aliases":["नमक"]`,
		`"price_checked_at":"2026-12-11T05:12:00.000000000Z"`,
		`"price_change":{`, `"old_selling_paise":null`, `"new_selling_paise":2800`, `"source":"manual"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("payload lacks %s:\n%s", want, s)
		}
	}
	ch.Price, ch.Product.Aliases = nil, nil
	b, err = json.Marshal(PayloadFromChange(&ch))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "price_change") || !strings.Contains(string(b), `"aliases":[]`) {
		t.Errorf("payload without price change = %s", b)
	}
}
