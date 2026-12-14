package services

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ledger"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/whatsapp"
)

// RemindAfterDays is how long a customer owes before they show in the
// reminder list (owner decision, 2026-12-13).
const RemindAfterDays = 30

// Rules a message can run into.
const (
	RuleNoPhone = "no_phone" // the customer has no mobile number
)

// URLOpener opens a link outside the app: the wa.me link opens the
// owner's WhatsApp with the message typed in. Test and server-mode
// builds never open anything.
type URLOpener func(url string) error

// MessageStore is what Messages needs from local storage.
type MessageStore interface {
	RecordOpened(ctx context.Context, o whatsapp.Opened) error
	MessageLang(ctx context.Context) (whatsapp.Lang, error)
	LastReminders(ctx context.Context) (map[ids.CustomerID]time.Time, error)
}

// Messages is the "Send on WhatsApp" service: Go words every message, the
// owner reads it, and WhatsApp opens with it typed in for them to send.
type Messages struct {
	k       *customers.Khata
	store   MessageStore
	open    URLOpener
	session *Session
	now     func() time.Time
	log     *slog.Logger
}

// NewMessages returns the Messages service.
func NewMessages(k *customers.Khata, store MessageStore, open URLOpener, session *Session, now func() time.Time, log *slog.Logger) *Messages {
	return &Messages{k: k, store: store, open: open, session: session, now: now, log: log}
}

// MessageForm picks a message: an entry's, or a reminder when EntryID is
// empty. Lang "" means the language used last time.
type MessageForm struct {
	CustomerID string `json:"customerId"`
	EntryID    string `json:"entryId"`
	Lang       string `json:"lang"`
}

// MessageView is the preview the owner reads before opening WhatsApp.
type MessageView struct {
	Kind     string `json:"kind"`
	Lang     string `json:"lang"`
	Customer string `json:"customer"`
	Phone    string `json:"phone"` // 10 digits, "" when none
	Text     string `json:"text"`
	CanOpen  bool   `json:"canOpen"` // false without a phone number
}

// Preview words the message for the owner to read.
func (m *Messages) Preview(ctx context.Context, form MessageForm) (MessageView, error) {
	v, _, err := m.build(ctx, form)
	return v, err
}

// Open opens WhatsApp with the message typed in and remembers that it was
// opened. It never sends: the owner presses Send in WhatsApp.
func (m *Messages) Open(ctx context.Context, form MessageForm) (MessageView, error) {
	v, o, err := m.build(ctx, form)
	if err != nil {
		return MessageView{}, err
	}
	link, err := whatsapp.Link(v.Phone, v.Text)
	if err != nil {
		return MessageView{}, &Error{Code: CodeRule, Rule: RuleNoPhone, err: err}
	}
	if err := m.open(link); err != nil {
		// The link holds a phone number and the message: never log it.
		return MessageView{}, internalErr(ctx, m.log, "open whatsapp", errors.New("could not open the WhatsApp link"))
	}
	if o.ID, err = ids.New[ids.OpenedID](); err != nil {
		return MessageView{}, internalErr(ctx, m.log, "new opened id", err)
	}
	if err := m.store.RecordOpened(ctx, o); err != nil {
		return MessageView{}, internalErr(ctx, m.log, "record opened message", err)
	}
	m.log.InfoContext(ctx, "whatsapp opened", "kind", string(o.Kind), "lang", string(o.Lang))
	return v, nil
}

func (m *Messages) build(ctx context.Context, form MessageForm) (MessageView, whatsapp.Opened, error) {
	if _, err := m.session.Actor(); err != nil {
		return MessageView{}, whatsapp.Opened{}, &Error{Code: CodeLocked, err: err}
	}
	cid, err := ids.Parse[ids.CustomerID](form.CustomerID)
	if err != nil {
		return MessageView{}, whatsapp.Opened{}, fail(CodeNotFound, err)
	}
	lang, err := m.lang(ctx, form.Lang)
	if err != nil {
		return MessageView{}, whatsapp.Opened{}, err
	}
	msg, entry, phone, err := m.message(ctx, cid, form.EntryID)
	if err != nil {
		return MessageView{}, whatsapp.Opened{}, err
	}
	v := MessageView{
		Kind: string(msg.Kind), Lang: string(lang), Customer: msg.Customer, Phone: phone,
		Text: whatsapp.Text(lang, &msg), CanOpen: phone != "",
	}
	o := whatsapp.Opened{Customer: cid, Entry: entry, Kind: msg.Kind, Lang: lang, At: m.now().UTC()}
	return v, o, nil
}

func (m *Messages) lang(ctx context.Context, asked string) (whatsapp.Lang, error) {
	if asked != "" {
		l := whatsapp.Lang(asked)
		if !l.Valid() {
			return "", &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "lang", Code: "invalid"}}}
		}
		return l, nil
	}
	l, err := m.store.MessageLang(ctx)
	if err != nil {
		return "", internalErr(ctx, m.log, "read message language", err)
	}
	if !l.Valid() {
		l = whatsapp.Marathi
	}
	return l, nil
}

// message gathers what the text says: the entry and the balance just
// after it, or for a reminder the balance now.
func (m *Messages) message(ctx context.Context, cid ids.CustomerID, entryText string) (whatsapp.Message, ids.EntryID, string, error) {
	lines, row, err := m.k.History(ctx, cid)
	if errors.Is(err, customers.ErrNotFound) {
		return whatsapp.Message{}, ids.EntryID{}, "", fail(CodeNotFound, err)
	}
	if err != nil {
		return whatsapp.Message{}, ids.EntryID{}, "", internalErr(ctx, m.log, "load khata for message", err)
	}
	msg := whatsapp.Message{Customer: row.Name, Balance: row.Balance}
	if entryText == "" {
		msg.Kind, msg.At, msg.Since = whatsapp.KindReminder, m.now(), row.OwingSince
		return msg, ids.EntryID{}, row.Phone, nil
	}
	eid, err := ids.Parse[ids.EntryID](entryText)
	if err != nil {
		return whatsapp.Message{}, ids.EntryID{}, "", fail(CodeNotFound, err)
	}
	i := slices.IndexFunc(lines, func(l customers.Line) bool { return l.ID == eid })
	if i < 0 {
		return whatsapp.Message{}, ids.EntryID{}, "", fail(CodeNotFound, customers.ErrEntryNotFound)
	}
	l := &lines[i]
	msg.Kind, msg.Amount, msg.At, msg.Note = whatsapp.Kind(l.Kind), l.Amount, l.CreatedAt, l.Note
	msg.Balance, msg.Cash = l.Balance, l.Method == ledger.MethodCash
	if l.Kind == ledger.KindReversal {
		msg.Reason, msg.Note = l.Note, ""
		if j := slices.IndexFunc(lines, func(o customers.Line) bool { return o.ID == l.ReversesEntryID }); j >= 0 {
			msg.Original = lines[j].CreatedAt
		}
	}
	return msg, eid, row.Phone, nil
}

// DueRow is one customer in the reminder list.
type DueRow struct {
	Customer     CustomerRow `json:"customer"`
	LastReminded string      `json:"lastReminded"` // UTC RFC 3339, "" when never
}

// Due lists active customers who have owed for RemindAfterDays or more,
// longest first.
func (m *Messages) Due(ctx context.Context) ([]DueRow, error) {
	if _, err := m.session.Actor(); err != nil {
		return nil, &Error{Code: CodeLocked, err: err}
	}
	last, err := m.store.LastReminders(ctx)
	if err != nil {
		return nil, internalErr(ctx, m.log, "list reminders", err)
	}
	now := m.now()
	rows := m.k.List(customers.Query{Filter: customers.FilterDues, Sort: customers.SortOldest})
	out := make([]DueRow, 0, len(rows))
	for i := range rows {
		r := customerRowOf(&rows[i], now)
		if !r.Active || r.State != StateDue || r.DueDays < RemindAfterDays {
			continue
		}
		d := DueRow{Customer: r}
		if at, ok := last[rows[i].ID]; ok {
			d.LastReminded = at.UTC().Format(time.RFC3339)
		}
		out = append(out, d)
	}
	return out, nil
}
