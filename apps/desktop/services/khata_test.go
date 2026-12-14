package services

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/backup"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

const ownerPassword = "Counter@2580"

// shop is a whole desktop engine over a real SQLite file, with the owner
// set up and signed in.
type shop struct {
	db       *sqlite.DB
	now      *time.Time
	session  *Session
	khata    *Khata
	access   *Access
	settings *Settings
	app      *App
	owner    auth.Person
	logs     *bytes.Buffer
	opened   []string
	messages *Messages
	links    []string // WhatsApp links "opened"; tests never open anything
	linkErr  error
	key      string // the recovery key from setup
}

func newShop(t testing.TB) *shop {
	t.Helper()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "data", "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	id, err := db.Bootstrap(ctx, testutil.T0)
	if err != nil {
		t.Fatal(err)
	}
	now := testutil.T0
	clock := func() time.Time { return now }
	s := &shop{db: db, now: &now, logs: &bytes.Buffer{}}
	log := slog.New(slog.NewJSONHandler(s.logs, nil))
	s.session = NewSession(db, clock)
	access, err := auth.NewAccess(db, auth.Config{
		Store: id.Store, Device: id.Device, Now: clock, NewID: ids.New[[16]byte], Rand: rand.Reader,
		Hash: auth.HashParams{Time: 1, Memory: 64, Threads: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	k, err := customers.Open(ctx, db, customers.Config{Store: id.Store, Device: id.Device, Now: clock, NewID: ids.New[[16]byte]})
	if err != nil {
		t.Fatal(err)
	}
	backups := backup.New(db, filepath.Join(t.TempDir(), "backups"), kolkata, clock)
	s.access = NewAccess(access, db, id.Store, s.session, clock, log)
	s.khata = NewKhata(k, db, id.Store, s.session, clock, log)
	s.settings = NewSettings(db, backups, func(dir string) error { s.opened = append(s.opened, dir); return nil }, s.session, clock, log)
	s.app = NewApp(db, s.session, "0.2.0", log)
	s.messages = NewMessages(k, db, func(u string) error {
		if s.linkErr != nil {
			return s.linkErr
		}
		s.links = append(s.links, u)
		return nil
	}, s.session, clock, log)
	me, err := s.access.Setup(ctx, SetupForm{Name: "Suresh Patel", Login: "suresh", Password: ownerPassword, Confirm: ownerPassword})
	if err != nil {
		t.Fatal(err)
	}
	s.owner = auth.Person{ID: id.Owner, Name: me.Me.Name, Role: auth.RoleOwner}
	s.key = me.RecoveryKey
	return s
}

// signInHelper records Raju, a helper from before December 2026, and
// signs him in, to prove Go still refuses owner-only actions to that role.
func (s *shop) signInHelper(t *testing.T) string {
	t.Helper()
	id := testutil.ID[ids.PersonID](77)
	if err := s.db.CreatePerson(ctx, s.storeID(t), id, "Raju", auth.RoleHelper, nil, testutil.T0); err != nil {
		t.Fatal(err)
	}
	if err := s.session.Start(ctx, auth.Person{ID: id, Name: "Raju", Role: auth.RoleHelper}); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

func (s *shop) storeID(t *testing.T) ids.StoreID {
	t.Helper()
	id, err := s.db.Bootstrap(ctx, testutil.T0)
	if err != nil {
		t.Fatal(err)
	}
	return id.Store
}

// signOut ends the session.
func (s *shop) signOut(t *testing.T) {
	t.Helper()
	if err := s.session.End(ctx); err != nil {
		t.Fatal(err)
	}
}

func (s *shop) customer(t testing.TB, name string) CustomerDetail {
	t.Helper()
	d, err := s.khata.AddCustomer(ctx, CustomerForm{Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func (s *shop) give(t testing.TB, id, kind, amount string) EntrySaved {
	t.Helper()
	// Confirmed: these tests build histories; the warnings have their own tests.
	sv, err := s.khata.AddEntry(ctx, EntryForm{CustomerID: id, Kind: kind, Method: "cash", Amount: amount, Confirmed: true})
	if err != nil {
		t.Fatal(err)
	}
	return sv
}

func wireOf(t *testing.T, err error) wire {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	var w wire
	if e := json.Unmarshal(MarshalError(err), &w); e != nil {
		t.Fatal(e)
	}
	return w
}

func TestKhata_CounterFlow(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Ramesh P.")
	if c.Row.State != StateClear || c.Row.Balance != "₹0" || len(c.Lines) != 0 {
		t.Fatalf("new customer = %+v", c.Row)
	}
	ck, err := s.khata.Check(ctx, EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "110", Note: " atta "})
	if err != nil || ck.Amount != "₹110" || ck.Paise != 11000 || ck.Note != "atta" || ck.Before != "₹0" || ck.BeforeState != StateClear ||
		ck.After != "₹110" || ck.AfterState != StateDue || len(ck.Warnings) != 0 || ck.Customer.Name != "Ramesh P." || ck.EntryID == "" {
		t.Fatalf("Check = %+v %v", ck, err)
	}
	if w := wireOf(t, func() error {
		_, err := s.khata.Check(ctx, EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "1.234"})
		return err
	}()); w.Code != CodeValidation || w.Fields[0].Field != "amount" {
		t.Fatalf("bad amount: %+v", w)
	}
	sv, err := s.khata.AddEntry(ctx, EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "110", EntryID: ck.EntryID})
	if err != nil || sv.EntryID != ck.EntryID || sv.Replayed {
		t.Fatalf("save with the review's ID = %+v %v", sv, err)
	}
	if sv.Amount != "₹110" || sv.Customer.Row.Balance != "₹110" || !sv.CanUndo || sv.Customer.Lines[0].By != "Suresh Patel" {
		t.Fatalf("saved = %+v", sv)
	}
	if !sv.Customer.Lines[0].CanUndo || !sv.Customer.Lines[0].CanReverse || sv.Customer.Lines[0].InCloud {
		t.Fatalf("line = %+v", sv.Customer.Lines[0])
	}
	*s.now = s.now.Add(time.Hour)
	sv = s.give(t, c.Row.ID, "received", "150")
	if sv.Customer.Row.State != StateAdvance || sv.Customer.Row.Balance != "₹40" {
		t.Fatalf("advance = %+v", sv.Customer.Row)
	}
	if sv.Customer.Lines[1].CanUndo {
		t.Fatal("an hour-old entry offers undo")
	}
	ov, err := s.khata.Overview(ctx, CustomerQuery{Filter: "all", Sort: "name"})
	if err != nil || ov.Metrics.GivenToday != "₹110" || ov.Metrics.ReceivedToday != "₹150" || ov.Metrics.Due != "₹0" || ov.Counts.All != 1 {
		t.Fatalf("Overview = %+v %v", ov.Metrics, err)
	}
}

func TestKhata_ReverseNeedsAReasonAndKeepsTheOriginal(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Ramesh")
	sv := s.give(t, c.Row.ID, "udhaar", "110")
	form := ReverseForm{CustomerID: c.Row.ID, EntryID: sv.EntryID, Reason: " "}
	if w := wireOf(t, func() error { _, err := s.khata.Reverse(ctx, form); return err }()); w.Code != CodeValidation || w.Fields[0].Field != "reason" {
		t.Fatalf("no reason: %+v", w)
	}
	form.Reason = "wrong customer"
	r, err := s.khata.Reverse(ctx, form)
	if err != nil || r.Customer.Row.State != StateClear || !r.Customer.Lines[1].Reversed || r.Customer.Lines[0].Kind != "reversal" {
		t.Fatalf("Reverse = %+v %v", r, err)
	}
	if r.Customer.Lines[0].CanReverse || r.Customer.Lines[0].Reverses != sv.EntryID || r.Customer.Lines[0].By != "Suresh Patel" {
		t.Fatalf("reversal line = %+v", r.Customer.Lines[0])
	}
	if w := wireOf(t, func() error { _, err := s.khata.Reverse(ctx, form); return err }()); w.Code != CodeRule || w.Rule != RuleAlreadyReversed {
		t.Fatalf("again: %+v", w)
	}
	if !strings.Contains(s.logs.String(), "entry reversed") {
		t.Fatal("reversal not logged")
	}
}

func TestKhata_OldHelperRoleIsStillRefusedOwnerActions(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Ramesh")
	byOwner := s.give(t, c.Row.ID, "udhaar", "40")
	s.signInHelper(t)
	if w := wireOf(t, func() error { _, err := s.khata.Undo(ctx, c.Row.ID, byOwner.EntryID); return err }()); w.Rule != RuleUndoNotYours {
		t.Fatalf("helper undoing the owner's entry: %+v", w)
	}
	sv := s.give(t, c.Row.ID, "received", "10")
	if w := wireOf(t, func() error {
		_, err := s.khata.Reverse(ctx, ReverseForm{CustomerID: c.Row.ID, EntryID: sv.EntryID, Reason: "x"})
		return err
	}()); w.Code != CodeForbidden {
		t.Fatalf("helper reversal: %+v", w)
	}
	if w := wireOf(t, func() error { _, err := s.khata.UpdateCustomer(ctx, c.Row.ID, CustomerForm{Name: "X"}); return err }()); w.Code != CodeForbidden {
		t.Fatalf("helper edit: %+v", w)
	}
}

func TestKhata_UndoAndOpening(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Ramesh")
	op, err := s.khata.AddOpening(ctx, OpeningForm{CustomerID: c.Row.ID, Amount: "1240", Note: "paper book"})
	if err != nil || op.Kind != "opening" || !op.Customer.HasOpening || op.Customer.Row.Balance != "₹1,240" {
		t.Fatalf("opening = %+v %v", op, err)
	}
	if w := wireOf(t, func() error {
		_, err := s.khata.AddOpening(ctx, OpeningForm{CustomerID: c.Row.ID, Amount: "1"})
		return err
	}()); w.Rule != RuleOpeningExists {
		t.Fatalf("second opening: %+v", w)
	}
	u, err := s.khata.Undo(ctx, c.Row.ID, op.EntryID)
	if err != nil || u.Customer.HasOpening || u.Customer.Row.State != StateClear || u.CanUndo {
		t.Fatalf("undo = %+v %v", u, err)
	}
	adv, err := s.khata.AddOpening(ctx, OpeningForm{CustomerID: c.Row.ID, Advance: true, Amount: "300"})
	if err != nil || adv.Customer.Row.State != StateAdvance {
		t.Fatalf("advance opening = %+v %v", adv.Customer.Row, err)
	}
	*s.now = s.now.Add(3 * time.Minute)
	if w := wireOf(t, func() error { _, err := s.khata.Undo(ctx, c.Row.ID, adv.EntryID); return err }()); w.Rule != RuleUndoExpired {
		t.Fatalf("late undo: %+v", w)
	}
}

func TestKhata_CustomersListEditRemove(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	a := s.customer(t, "Asha")
	b, err := s.khata.AddCustomer(ctx, CustomerForm{Name: "Bhola", Phone: "98765 43210", Limit: "100"})
	if err != nil || b.Row.Limit != "₹100" || b.Form.Limit != "100" || b.Form.Phone != "9876543210" {
		t.Fatalf("Bhola = %+v %v", b, err)
	}
	w := wireOf(t, func() error {
		_, err := s.khata.AddCustomer(ctx, CustomerForm{Name: "", Phone: "9876543210"})
		return err
	}())
	if w.Code != CodeValidation || len(w.Fields) != 2 || w.Fields[1].Code != "phone_taken" {
		t.Fatalf("bad customer: %+v", w)
	}
	sv := s.give(t, b.Row.ID, "udhaar", "150")
	if !sv.OverLimit || !sv.Customer.Row.OverLimit {
		t.Fatal("over limit not reported")
	}
	*s.now = s.now.Add(49 * time.Hour)
	ov, _ := s.khata.Overview(ctx, CustomerQuery{Filter: "dues", Sort: "oldest"})
	if len(ov.Rows) != 1 || ov.Rows[0].Name != "Bhola" || ov.Rows[0].DueDays != 2 || ov.Metrics.OverLimit != 1 || ov.Counts.Dues != 1 {
		t.Fatalf("dues = %+v", ov)
	}
	if w := wireOf(t, func() error { _, err := s.khata.SetCustomerActive(ctx, b.Row.ID, false); return err }()); w.Rule != RuleHasBalance {
		t.Fatalf("remove owing: %+v", w)
	}
	d, err := s.khata.SetCustomerActive(ctx, a.Row.ID, false)
	if err != nil || d.Row.Active {
		t.Fatalf("remove = %+v %v", d.Row, err)
	}
}

func TestKhata_EntryForRemovedCustomerIsARule(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	a := s.customer(t, "Asha")
	if _, err := s.khata.SetCustomerActive(ctx, a.Row.ID, false); err != nil {
		t.Fatal(err)
	}
	_, err := s.khata.AddEntry(ctx, EntryForm{CustomerID: a.Row.ID, Kind: "udhaar", Amount: "1"})
	if w := wireOf(t, err); w.Rule != RuleCustomerRemoved {
		t.Fatalf("entry for removed: %+v", w)
	}
	ov, _ := s.khata.Overview(ctx, CustomerQuery{Filter: "removed"})
	if len(ov.Rows) != 1 || ov.Counts.Removed != 1 || ov.Counts.All != 0 {
		t.Fatalf("removed tab = %+v", ov)
	}
	back, err := s.khata.SetCustomerActive(ctx, a.Row.ID, true)
	if err != nil || !back.Row.Active {
		t.Fatal(err)
	}
	upd, err := s.khata.UpdateCustomer(ctx, a.Row.ID, CustomerForm{Name: "Asha Ben", Note: "Gali 3"})
	if err != nil || upd.Row.Name != "Asha Ben" || upd.Row.Note != "Gali 3" {
		t.Fatalf("update = %+v %v", upd.Row, err)
	}
}

func TestKhata_PickAndPaging(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	for _, n := range []string{"Ramesh", "Ram Lal", "Sita", "Rani", "Rakesh", "Raju", "Ravi", "Rahul", "Rohit", "Ratan"} {
		s.customer(t, n)
	}
	picks, err := s.khata.Pick(ctx, "ra")
	if err != nil || len(picks) != pickLimit {
		t.Fatalf("Pick = %d %v", len(picks), err)
	}
	all, _ := s.khata.Pick(ctx, "")
	if len(all) != pickLimit {
		t.Fatalf("empty pick = %d", len(all))
	}
	c := s.customer(t, "Many")
	for range 105 {
		s.give(t, c.Row.ID, "udhaar", "1")
	}
	d, err := s.khata.Customer(ctx, c.Row.ID, 0)
	if err != nil || len(d.Lines) != defaultLines || d.TotalLines != 105 || d.Row.Balance != "₹105" {
		t.Fatalf("page 1 = %d of %d %v", len(d.Lines), d.TotalLines, err)
	}
	d, _ = s.khata.Customer(ctx, c.Row.ID, 200)
	if len(d.Lines) != 105 || d.Lines[104].Balance != "₹1" {
		t.Fatalf("all = %d, oldest balance %s", len(d.Lines), d.Lines[104].Balance)
	}
}

func TestKhata_BadIDsAndLocked(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Asha")
	for name, call := range map[string]func() error{
		"customer": func() error { _, err := s.khata.Customer(ctx, "nope", 0); return err },
		"missing":  func() error { _, err := s.khata.Customer(ctx, testutil.ID[ids.CustomerID](99).String(), 0); return err },
		"entry":    func() error { _, err := s.khata.AddEntry(ctx, EntryForm{CustomerID: "x"}); return err },
		"undo":     func() error { _, err := s.khata.Undo(ctx, c.Row.ID, "x"); return err },
		"reverse": func() error {
			_, err := s.khata.Reverse(ctx, ReverseForm{CustomerID: c.Row.ID, EntryID: "x"})
			return err
		},
		"check":     func() error { _, err := s.khata.Check(ctx, EntryForm{CustomerID: "x"}); return err },
		"similar":   func() error { _, err := s.khata.Similar(ctx, "Asha", "x"); return err },
		"no entry":  func() error { _, err := s.khata.Undo(ctx, c.Row.ID, testutil.ID[ids.EntryID](5).String()); return err },
		"opening":   func() error { _, err := s.khata.AddOpening(ctx, OpeningForm{CustomerID: "x"}); return err },
		"update":    func() error { _, err := s.khata.UpdateCustomer(ctx, "x", CustomerForm{}); return err },
		"setactive": func() error { _, err := s.khata.SetCustomerActive(ctx, "x", true); return err },
	} {
		if w := wireOf(t, call()); w.Code != CodeNotFound {
			t.Errorf("%s: %+v", name, w)
		}
	}
	s.signOut(t)
	for name, call := range map[string]func() error{
		"overview": func() error { _, err := s.khata.Overview(ctx, CustomerQuery{}); return err },
		"pick":     func() error { _, err := s.khata.Pick(ctx, ""); return err },
		"customer": func() error { _, err := s.khata.Customer(ctx, c.Row.ID, 0); return err },
		"add":      func() error { _, err := s.khata.AddCustomer(ctx, CustomerForm{Name: "x"}); return err },
		"entry":    func() error { _, err := s.khata.AddEntry(ctx, EntryForm{CustomerID: c.Row.ID}); return err },
		"check":    func() error { _, err := s.khata.Check(ctx, EntryForm{CustomerID: c.Row.ID}); return err },
		"similar":  func() error { _, err := s.khata.Similar(ctx, "Asha", ""); return err },
	} {
		if w := wireOf(t, call()); w.Code != CodeLocked {
			t.Errorf("%s while locked: %+v", name, w)
		}
	}
}

func TestKhata_WarningsNeedConfirmAndSaveOnce(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Gurpreet Singh")
	for _, a := range []string{"100", "120", "90"} {
		s.give(t, c.Row.ID, "udhaar", a)
		*s.now = s.now.Add(time.Hour)
	}
	s.give(t, c.Row.ID, "udhaar", "110")
	*s.now = s.now.Add(2 * time.Minute)
	form := EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "110"}
	ck, err := s.khata.Check(ctx, form)
	if err != nil || len(ck.Warnings) != 1 || ck.Warnings[0] != (EntryWarning{Code: "duplicate", Minutes: 2, By: "Suresh Patel"}) {
		t.Fatalf("duplicate = %+v %v", ck.Warnings, err)
	}
	ck, _ = s.khata.Check(ctx, EntryForm{CustomerID: c.Row.ID, Kind: "udhaar", Amount: "1100"})
	if len(ck.Warnings) != 1 || ck.Warnings[0].Code != "unusual" || ck.Warnings[0].Typical != "₹110" {
		t.Fatalf("unusual = %+v", ck.Warnings)
	}
	ck, _ = s.khata.Check(ctx, EntryForm{CustomerID: c.Row.ID, Kind: "received", Method: "cash", Amount: "500"})
	if len(ck.Warnings) != 1 || ck.Warnings[0].Advance != "₹80" || ck.AfterState != StateAdvance {
		t.Fatalf("advance = %+v", ck)
	}
	form.EntryID = ck.EntryID
	if w := wireOf(t, func() error { _, err := s.khata.AddEntry(ctx, form); return err }()); w.Rule != RuleNeedsConfirm {
		t.Fatalf("unconfirmed: %+v", w)
	}
	form.Confirmed = true
	first, err := s.khata.AddEntry(ctx, form)
	if err != nil || first.Customer.Row.Balance != "₹530" {
		t.Fatalf("confirmed = %+v %v", first.Customer.Row, err)
	}
	again, err := s.khata.AddEntry(ctx, form)
	if err != nil || !again.Replayed || again.EntryID != first.EntryID || again.Customer.TotalLines != 5 {
		t.Fatalf("second Enter = %+v %v", again, err)
	}
	form.EntryID = "not-an-id"
	if w := wireOf(t, func() error { _, err := s.khata.AddEntry(ctx, form); return err }()); w.Code != CodeValidation || w.Fields[0].Field != "entryId" {
		t.Fatalf("bad id: %+v", w)
	}
}

func TestKhata_SimilarNames(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	first := s.customer(t, "Ramesh Kumar")
	got, err := s.khata.Similar(ctx, "ramesh kumar", "")
	if err != nil || len(got) != 1 || got[0].ID != first.Row.ID {
		t.Fatalf("Similar = %+v %v", got, err)
	}
	if got, _ := s.khata.Similar(ctx, "Ramesh Kumar", first.Row.ID); len(got) != 0 {
		t.Fatalf("editing lists itself: %+v", got)
	}
	if w := wireOf(t, func() error { _, err := s.khata.AddCustomer(ctx, CustomerForm{Name: "Ramesh  Kumar"}); return err }()); w.Rule != RuleSimilarName {
		t.Fatalf("namesake: %+v", w)
	}
	if d, err := s.khata.AddCustomer(ctx, CustomerForm{Name: "Ramesh Kumar", Note: "Station road", ConfirmSimilar: true}); err != nil || d.Row.Note != "Station road" {
		t.Fatalf("confirmed namesake = %+v %v", d.Row, err)
	}
}

func TestKhata_DayClose(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	c := s.customer(t, "Ramesh Kumar")
	s.give(t, c.Row.ID, "udhaar", "200")
	s.give(t, c.Row.ID, "received", "50")
	day, err := s.khata.Day(ctx, -1)
	if err != nil || day.Back != 0 || day.Given != "₹200" || day.GivenCount != 1 || day.Received != "₹50" ||
		day.Cash != "₹50" || day.UPI != "₹0" || day.ReceivedOther != "" || !slices.Equal(day.NewCustomers, []string{"Ramesh Kumar"}) || day.Date == "" {
		t.Fatalf("day = %+v %v", day, err)
	}
	if day, _ = s.khata.Day(ctx, 1); day.Given != "₹0" || day.NewCustomers == nil || len(day.NewCustomers) != 0 {
		t.Fatalf("yesterday = %+v", day)
	}
}
