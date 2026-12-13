package sync

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestPayloadFromCustomer(t *testing.T) {
	t.Parallel()
	c := customers.Change{
		Customer: customers.Customer{
			ID: testutil.ID[ids.CustomerID](1), StoreID: testutil.ID[ids.StoreID](1),
			Name: "Ramesh", Phone: "9876543210", Note: "Gali 3", CreditLimit: 200000, Active: true,
			CreatedAt: testutil.T0, UpdatedAt: testutil.T0,
		},
		By: testutil.ID[ids.PersonID](2), Device: testutil.ID[ids.DeviceID](3),
	}
	b, err := json.Marshal(PayloadFromCustomer(&c))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"credit_limit_paise":200000`, `"phone":"9876543210"`, `"created_at":"2026-12-11T05:12:00.000000000Z"`, `"active":true`} {
		if !strings.Contains(s, want) {
			t.Errorf("payload %s lacks %s", s, want)
		}
	}
	c.Customer.CreditLimit = 0
	b, _ = json.Marshal(PayloadFromCustomer(&c))
	if !strings.Contains(string(b), `"credit_limit_paise":null`) {
		t.Errorf("no limit: %s", b)
	}
}

func TestPayloadFromPerson_NeverCarriesThePIN(t *testing.T) {
	t.Parallel()
	c := auth.PersonChange{
		Person: auth.Person{ID: testutil.ID[ids.PersonID](1), StoreID: testutil.ID[ids.StoreID](1), Name: "Raju", Role: auth.RoleHelper, Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0},
		Device: testutil.ID[ids.DeviceID](3),
	}
	b, err := json.Marshal(PayloadFromPerson(&c))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "argon2id") || strings.Contains(strings.ToLower(string(b)), "pin") {
		t.Fatalf("payload leaks the PIN: %s", b)
	}
	if !strings.Contains(string(b), `"role":"helper"`) {
		t.Fatalf("payload = %s", b)
	}
}

func TestPayloadFromCategory(t *testing.T) {
	t.Parallel()
	ch := catalog.CategoryChange{
		Category: catalog.Category{
			ID: testutil.ID[ids.CategoryID](1), StoreID: testutil.ID[ids.StoreID](2), Name: "Rice", NameMr: "तांदूळ",
			Active: true, CreatedAt: testutil.T0, UpdatedAt: testutil.T0, UpdatedBy: testutil.ID[ids.PersonID](3),
		},
		Device: testutil.ID[ids.DeviceID](4),
	}
	p := PayloadFromCategory(&ch)
	if p.ParentID != nil || p.Name != "Rice" || p.NameMr != "तांदूळ" || !p.Active || p.UpdatedAt != testutil.T0.UTC().Format(TimeLayout) || p.DeviceID != ch.Device {
		t.Fatalf("payload = %+v", p)
	}
	ch.Category.Parent = testutil.ID[ids.CategoryID](9)
	if p = PayloadFromCategory(&ch); p.ParentID == nil || *p.ParentID != ch.Category.Parent {
		t.Fatalf("parent = %v", p.ParentID)
	}
	if !EntityCategory.Valid() {
		t.Fatal("category is a synced entity")
	}
}
