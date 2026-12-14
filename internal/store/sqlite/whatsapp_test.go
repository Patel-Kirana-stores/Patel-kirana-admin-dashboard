package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/whatsapp"
)

func TestWhatsApp_RecordOpenedRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	now := testutil.T0
	k := openKhata(t, db, &now)
	actor := auth.Actor{Person: owner, Role: auth.RoleOwner}
	c, err := k.Add(ctx, actor, customers.Input{Name: "Mohan", Phone: "9876543210"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := k.AddEntry(ctx, actor, customers.EntryInput{Customer: c.ID, Kind: ledger.KindUdhaar, Amount: "120"})
	if err != nil {
		t.Fatal(err)
	}
	if l, err := db.MessageLang(ctx); err != nil || l != whatsapp.Marathi {
		t.Fatalf("default MessageLang() = %q, %v; want mr", l, err)
	}
	if err := db.RecordOpened(ctx, whatsapp.Opened{
		ID: testutil.ID[ids.OpenedID](1), Customer: c.ID, Entry: e.Entry.ID, Kind: whatsapp.KindUdhaar, Lang: whatsapp.English, At: now,
	}); err != nil {
		t.Fatal(err)
	}
	if l, _ := db.MessageLang(ctx); l != whatsapp.English {
		t.Fatalf("MessageLang() after opening in English = %q", l)
	}
	got, err := db.MessagedEntries(ctx, c.ID)
	if err != nil || len(got) != 1 || !got[e.Entry.ID] {
		t.Fatalf("MessagedEntries() = %v, %v", got, err)
	}
	for i, at := range []time.Time{now.Add(time.Hour), now.Add(2 * time.Hour)} {
		if err := db.RecordOpened(ctx, whatsapp.Opened{
			ID: testutil.ID[ids.OpenedID](uint64(10 + i)), Customer: c.ID, Kind: whatsapp.KindReminder, Lang: whatsapp.Marathi, At: at,
		}); err != nil {
			t.Fatal(err)
		}
	}
	last, err := db.LastReminders(ctx)
	if err != nil || !last[c.ID].Equal(now.Add(2*time.Hour)) || len(last) != 1 {
		t.Fatalf("LastReminders() = %v, %v", last, err)
	}
	if got, _ := db.MessagedEntries(ctx, c.ID); len(got) != 1 {
		t.Fatalf("reminders counted as messaged entries: %v", got)
	}
}

func TestWhatsApp_DatabaseRefusesBadRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, _ := openTemp(t)
	seed(t, db)
	now := testutil.T0
	k := openKhata(t, db, &now)
	c, err := k.Add(ctx, auth.Actor{Person: owner, Role: auth.RoleOwner}, customers.Input{Name: "Mohan"})
	if err != nil {
		t.Fatal(err)
	}
	bad := map[string]whatsapp.Opened{
		"unknown customer":    {Customer: testutil.ID[ids.CustomerID](999), Kind: whatsapp.KindReminder, Lang: whatsapp.English},
		"entry kind no entry": {Customer: c.ID, Kind: whatsapp.KindUdhaar, Lang: whatsapp.English},
		"reminder with entry": {Customer: c.ID, Entry: testutil.ID[ids.EntryID](5), Kind: whatsapp.KindReminder, Lang: whatsapp.English},
		"bad language":        {Customer: c.ID, Kind: whatsapp.KindReminder, Lang: "hi"},
		"bad kind":            {Customer: c.ID, Kind: "statement", Lang: whatsapp.English},
	}
	n := uint64(100)
	for name, o := range bad {
		n++
		o.ID, o.At = testutil.ID[ids.OpenedID](n), now
		if err := db.RecordOpened(ctx, o); err == nil {
			t.Errorf("%s: RecordOpened() accepted it", name)
		}
	}
	if l, _ := db.MessageLang(ctx); l != whatsapp.Marathi {
		t.Fatalf("a refused row changed the language to %q", l)
	}
}
