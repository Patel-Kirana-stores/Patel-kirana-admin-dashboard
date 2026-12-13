package services

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
)

// Ledger paging: the customer pane shows the newest entries and loads
// older ones in pages (AGENTS.md §6.2).
const (
	defaultLines = 100
	maxLines     = 5000
	pickLimit    = 8
)

// KhataPeople names the people who made entries, and says which entries
// were already opened in WhatsApp.
type KhataPeople interface {
	PeopleNames(ctx context.Context, store ids.StoreID) (map[ids.PersonID]string, error)
	MessagedEntries(ctx context.Context, customer ids.CustomerID) (map[ids.EntryID]bool, error)
}

// Khata is the Khata screen's service: customers, entries, corrections.
type Khata struct {
	k       *customers.Khata
	people  KhataPeople
	storeID ids.StoreID
	session *Session
	now     func() time.Time
	log     *slog.Logger
}

// NewKhata returns the Khata service.
func NewKhata(k *customers.Khata, people KhataPeople, storeID ids.StoreID, session *Session, now func() time.Time, log *slog.Logger) *Khata {
	return &Khata{k: k, people: people, storeID: storeID, session: session, now: now, log: log}
}

// CustomerQuery is the list's search box, filter tab and sort.
type CustomerQuery struct {
	Text   string `json:"text"`
	Filter string `json:"filter"`
	Sort   string `json:"sort"`
}

// Overview is the Khata screen's left side: metrics, tab counts and the
// customers matching the query.
type Overview struct {
	Metrics KhataMetrics  `json:"metrics"`
	Rows    []CustomerRow `json:"rows"`
	Counts  struct {
		All     int `json:"all"`
		Dues    int `json:"dues"`
		Removed int `json:"removed"`
	} `json:"counts"`
}

// Overview lists customers and the day's numbers.
func (s *Khata) Overview(ctx context.Context, q CustomerQuery) (Overview, error) {
	if _, err := s.actor(); err != nil {
		return Overview{}, err
	}
	filter, sort := customers.Filter(q.Filter), customers.Sort(q.Sort)
	if !filter.Valid() {
		filter = customers.FilterAll
	}
	if !sort.Valid() {
		sort = customers.SortName
	}
	day, err := s.k.Today(ctx, kolkata)
	if err != nil {
		return Overview{}, s.internal(ctx, "read today's totals", err)
	}
	t := s.k.Totals()
	now := s.now()
	var out Overview
	out.Metrics = KhataMetrics{
		Due: t.Due.String(), Owing: t.Owing, Customers: t.Active, OverLimit: t.OverLimit,
		GivenToday: day.Given.String(), GivenCount: day.GivenEntries,
		ReceivedToday: day.Received.String(), ReceivedCount: day.ReceivedEntries,
		ReceivedCash: day.ReceivedCash.String(), ReceivedUPI: day.ReceivedUPI.String(),
	}
	rows := s.k.List(customers.Query{Text: q.Text, Filter: filter, Sort: sort})
	out.Rows = make([]CustomerRow, len(rows))
	for i := range rows {
		out.Rows[i] = customerRowOf(&rows[i], now)
	}
	out.Counts.All = len(s.k.List(customers.Query{Filter: customers.FilterAll}))
	out.Counts.Dues = t.Owing
	out.Counts.Removed = len(s.k.List(customers.Query{Filter: customers.FilterRemoved}))
	return out, nil
}

// DayClose is one day's figures for closing the shop. ReceivedOther is
// payments saved before cash or UPI was recorded ("" when there are none).
type DayClose struct {
	Date          string   `json:"date"` // start of the day, UTC RFC 3339
	Back          int      `json:"back"` // days before today
	Given         string   `json:"given"`
	GivenCount    int      `json:"givenCount"`
	Received      string   `json:"received"`
	ReceivedCount int      `json:"receivedCount"`
	Cash          string   `json:"cash"`
	UPI           string   `json:"upi"`
	ReceivedOther string   `json:"receivedOther"`
	NewCustomers  []string `json:"newCustomers"`
}

// Day returns the figures for the day back days before today.
func (s *Khata) Day(ctx context.Context, back int) (DayClose, error) {
	if _, err := s.actor(); err != nil {
		return DayClose{}, err
	}
	back = min(max(back, 0), customers.MaxDaysBack)
	r, err := s.k.Day(ctx, kolkata, back)
	if err != nil {
		return DayClose{}, s.internal(ctx, "read the day's totals", err)
	}
	out := DayClose{
		Date: r.Date.UTC().Format(time.RFC3339), Back: back,
		Given: r.Given.String(), GivenCount: r.GivenEntries,
		Received: r.Received.String(), ReceivedCount: r.ReceivedEntries,
		Cash: r.ReceivedCash.String(), UPI: r.ReceivedUPI.String(),
		NewCustomers: append([]string{}, r.NewCustomers...),
	}
	if other := r.Received - r.ReceivedCash - r.ReceivedUPI; other > 0 {
		out.ReceivedOther = other.String()
	}
	return out, nil
}

// Pick is the F2 quick entry's customer type-ahead: active customers only.
func (s *Khata) Pick(_ context.Context, text string) ([]CustomerRow, error) {
	if _, err := s.actor(); err != nil {
		return nil, err
	}
	sort := customers.SortRecent
	if strings.TrimSpace(text) != "" {
		sort = customers.SortName
	}
	rows := s.k.List(customers.Query{Text: text, Filter: customers.FilterAll, Sort: sort})
	now := s.now()
	out := make([]CustomerRow, 0, min(pickLimit, len(rows)))
	for i := range rows[:min(pickLimit, len(rows))] {
		out = append(out, customerRowOf(&rows[i], now))
	}
	return out, nil
}

// Customer returns one customer with their newest lines entries.
func (s *Khata) Customer(ctx context.Context, id string, lines int) (CustomerDetail, error) {
	actor, err := s.actor()
	if err != nil {
		return CustomerDetail{}, err
	}
	cid, err := ids.Parse[ids.CustomerID](id)
	if err != nil {
		return CustomerDetail{}, fail(CodeNotFound, err)
	}
	return s.detail(ctx, actor, cid, lines)
}

func (s *Khata) detail(ctx context.Context, actor auth.Actor, id ids.CustomerID, lines int) (CustomerDetail, error) {
	hist, row, err := s.k.History(ctx, id)
	if err != nil {
		return CustomerDetail{}, s.mapErr(ctx, "read customer", err)
	}
	people, err := s.people.PeopleNames(ctx, s.storeID)
	if err != nil {
		return CustomerDetail{}, s.internal(ctx, "read people", err)
	}
	messaged, err := s.people.MessagedEntries(ctx, id)
	if err != nil {
		return CustomerDetail{}, s.internal(ctx, "read messaged entries", err)
	}
	if lines <= 0 {
		lines = defaultLines
	}
	lines = min(lines, maxLines, len(hist))
	now := s.now()
	d := CustomerDetail{
		Row: customerRowOf(&row, now), Form: customerFormOf(&row.Customer),
		Lines: make([]LedgerLine, lines), TotalLines: len(hist),
		Since: row.CreatedAt.UTC().Format(time.RFC3339),
	}
	for i := range hist {
		if i < lines {
			d.Lines[i] = lineOf(&hist[i], people, actor, now)
			d.Lines[i].Messaged = messaged[hist[i].ID]
		}
		if hist[i].Kind == ledger.KindOpening && hist[i].ReversedBy.IsZero() {
			d.HasOpening = true
		}
	}
	return d, nil
}

// AddCustomer adds a customer. Anyone may; only the owner sets a limit.
func (s *Khata) AddCustomer(ctx context.Context, form CustomerForm) (CustomerDetail, error) {
	actor, err := s.actor()
	if err != nil {
		return CustomerDetail{}, err
	}
	row, err := s.k.Add(ctx, actor, form.input())
	if err != nil {
		return CustomerDetail{}, s.mapErr(ctx, "add customer", err)
	}
	return s.detail(ctx, actor, row.ID, 0)
}

// UpdateCustomer changes a customer's details. Owner only.
func (s *Khata) UpdateCustomer(ctx context.Context, id string, form CustomerForm) (CustomerDetail, error) {
	actor, cid, err := s.actorAnd(id)
	if err != nil {
		return CustomerDetail{}, err
	}
	if _, err := s.k.Update(ctx, actor, cid, form.input()); err != nil {
		return CustomerDetail{}, s.mapErr(ctx, "update customer", err)
	}
	return s.detail(ctx, actor, cid, 0)
}

// SetCustomerActive removes a settled customer or brings one back. Owner only.
func (s *Khata) SetCustomerActive(ctx context.Context, id string, active bool) (CustomerDetail, error) {
	actor, cid, err := s.actorAnd(id)
	if err != nil {
		return CustomerDetail{}, err
	}
	if _, err := s.k.SetActive(ctx, actor, cid, active); err != nil {
		return CustomerDetail{}, s.mapErr(ctx, "set customer active", err)
	}
	return s.detail(ctx, actor, cid, 0)
}

// Check reads an entry as typed: the balance it would leave and its
// warnings. The UI calls it as the amount changes (to show the line under
// the box) and again when the person asks to review, and saves with the
// EntryID it returns.
func (s *Khata) Check(ctx context.Context, form EntryForm) (EntryCheck, error) {
	if _, err := s.actor(); err != nil {
		return EntryCheck{}, err
	}
	cid, err := ids.Parse[ids.CustomerID](form.CustomerID)
	if err != nil {
		return EntryCheck{}, fail(CodeNotFound, err)
	}
	c, err := s.k.CheckEntry(ctx, customers.EntryInput{Customer: cid, Kind: ledger.Kind(form.Kind), Amount: form.Amount, Note: form.Note})
	if err != nil {
		return EntryCheck{}, s.mapErr(ctx, "check entry", err)
	}
	id, err := ids.New[ids.EntryID]()
	if err != nil {
		return EntryCheck{}, s.internal(ctx, "new entry id", err)
	}
	people, err := s.people.PeopleNames(ctx, s.storeID)
	if err != nil {
		return EntryCheck{}, s.internal(ctx, "read people", err)
	}
	return entryCheckOf(&c, form.Kind, id, people, s.now()), nil
}

// Similar lists active customers with a name like name, for the add
// customer form: "Already in the khata: Ramesh Kumar". except leaves out
// the customer being edited ("" for none).
func (s *Khata) Similar(_ context.Context, name, except string) ([]CustomerRow, error) {
	if _, err := s.actor(); err != nil {
		return nil, err
	}
	var self ids.CustomerID
	if except != "" {
		id, err := ids.Parse[ids.CustomerID](except)
		if err != nil {
			return nil, fail(CodeNotFound, err)
		}
		self = id
	}
	rows := s.k.Similar(name, self)
	now := s.now()
	out := make([]CustomerRow, len(rows))
	for i := range rows {
		out[i] = customerRowOf(&rows[i], now)
	}
	return out, nil
}

// AddEntry saves udhaar or a payment received. Saving the same EntryID
// again returns the entry already saved, so a double Enter saves once; an
// entry with warnings needs Confirmed (RuleNeedsConfirm).
func (s *Khata) AddEntry(ctx context.Context, form EntryForm) (EntrySaved, error) {
	actor, cid, err := s.actorAnd(form.CustomerID)
	if err != nil {
		return EntrySaved{}, err
	}
	in := customers.EntryInput{Method: ledger.Method(form.Method),
		Customer: cid, Kind: ledger.Kind(form.Kind), Amount: form.Amount, Note: form.Note, Confirmed: form.Confirmed,
	}
	if form.EntryID != "" {
		if in.ID, err = ids.Parse[ids.EntryID](form.EntryID); err != nil {
			return EntrySaved{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "entryId", Code: "invalid"}}, err: err}
		}
	}
	saved, err := s.k.AddEntry(ctx, actor, in)
	if err != nil {
		return EntrySaved{}, s.mapErr(ctx, "add entry", err)
	}
	return s.saved(ctx, actor, &saved)
}

// OpeningForm is a balance carried over from the paper book.
type OpeningForm struct {
	CustomerID string `json:"customerId"`
	Advance    bool   `json:"advance"` // the customer had paid ahead
	Amount     string `json:"amount"`
	Note       string `json:"note"`
}

// AddOpening records the opening balance. Owner only, once per customer.
func (s *Khata) AddOpening(ctx context.Context, form OpeningForm) (EntrySaved, error) {
	actor, cid, err := s.actorAnd(form.CustomerID)
	if err != nil {
		return EntrySaved{}, err
	}
	dir := ledger.Increase
	if form.Advance {
		dir = ledger.Decrease
	}
	saved, err := s.k.AddOpening(ctx, actor, cid, dir, form.Amount, form.Note)
	if err != nil {
		return EntrySaved{}, s.mapErr(ctx, "add opening balance", err)
	}
	return s.saved(ctx, actor, &saved)
}

// ReverseForm cancels an entry; it always needs a reason (PRD F3).
type ReverseForm struct {
	CustomerID string `json:"customerId"`
	EntryID    string `json:"entryId"`
	Reason     string `json:"reason"`
}

// Reverse cancels an entry with an opposite one. The original stays in the
// history with the reason, so nothing is ever lost.
func (s *Khata) Reverse(ctx context.Context, form ReverseForm) (EntrySaved, error) {
	actor, cid, err := s.actorAnd(form.CustomerID)
	if err != nil {
		return EntrySaved{}, err
	}
	eid, err := ids.Parse[ids.EntryID](form.EntryID)
	if err != nil {
		return EntrySaved{}, fail(CodeNotFound, err)
	}
	if strings.TrimSpace(form.Reason) == "" {
		return EntrySaved{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: customers.FieldReason, Code: "required"}}}
	}
	saved, err := s.k.Reverse(ctx, actor, cid, eid, form.Reason)
	if err != nil {
		return EntrySaved{}, s.mapErr(ctx, "reverse entry", err)
	}
	s.log.InfoContext(ctx, "entry reversed", "entry", eid.String())
	return s.saved(ctx, actor, &saved)
}

// Undo takes back the signed-in person's own entry saved moments ago.
func (s *Khata) Undo(ctx context.Context, customerID, entryID string) (EntrySaved, error) {
	actor, cid, err := s.actorAnd(customerID)
	if err != nil {
		return EntrySaved{}, err
	}
	eid, err := ids.Parse[ids.EntryID](entryID)
	if err != nil {
		return EntrySaved{}, fail(CodeNotFound, err)
	}
	saved, err := s.k.Undo(ctx, actor, cid, eid)
	if err != nil {
		return EntrySaved{}, s.mapErr(ctx, "undo entry", err)
	}
	return s.saved(ctx, actor, &saved)
}

func (s *Khata) saved(ctx context.Context, actor auth.Actor, sv *customers.Saved) (EntrySaved, error) {
	d, err := s.detail(ctx, actor, sv.Entry.CustomerID, 0)
	if err != nil {
		return EntrySaved{}, err
	}
	return EntrySaved{
		EntryID: sv.Entry.ID.String(), Kind: string(sv.Entry.Kind), Amount: sv.Entry.Amount.String(),
		Customer: d, OverLimit: sv.Entry.Kind == ledger.KindUdhaar && sv.Row.OverLimit(),
		CanUndo: sv.Entry.Kind != ledger.KindReversal && sv.Entry.CreatedBy == actor.Person, Replayed: sv.Replayed,
	}, nil
}

func (s *Khata) actor() (auth.Actor, error) {
	a, err := s.session.Actor()
	if err != nil {
		return auth.Actor{}, &Error{Code: CodeLocked, err: err}
	}
	return a, nil
}

func (s *Khata) actorAnd(customerID string) (auth.Actor, ids.CustomerID, error) {
	a, err := s.actor()
	if err != nil {
		return auth.Actor{}, ids.CustomerID{}, err
	}
	cid, err := ids.Parse[ids.CustomerID](customerID)
	if err != nil {
		return auth.Actor{}, ids.CustomerID{}, fail(CodeNotFound, err)
	}
	return a, cid, nil
}

func (s *Khata) mapErr(ctx context.Context, what string, err error) error {
	return mapErr(ctx, s.log, s.now(), what, err)
}

func (s *Khata) internal(ctx context.Context, what string, err error) error {
	return internalErr(ctx, s.log, what, err)
}
