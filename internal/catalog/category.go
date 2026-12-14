package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

// The owner sorts the shop into their own categories, each with optional
// subcategories (two levels, ADR 0008). Product.Category holds the ID of
// the category or subcategory, or "" for a product nobody has sorted. A
// deleted category is kept, inactive, so the change can reach other
// devices; its products read as not sorted.

// Unsorted is the filter key for products without a category.
const Unsorted = "none"

// MaxCategories bounds the list the owner manages.
const MaxCategories = 300

// Category errors.
var (
	ErrCategoryUnknown   = errors.New("catalog: unknown category")
	ErrCategoryDuplicate = errors.New("catalog: a category with this name already exists here")
	ErrTooManyCategories = errors.New("catalog: too many categories")
)

// Category is one of the owner's categories. Parent is zero for a top one.
type Category struct {
	ID        ids.CategoryID
	StoreID   ids.StoreID
	Parent    ids.CategoryID
	Name      string
	NameMr    string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
	UpdatedBy ids.PersonID
}

// CategoryChange is one category write and its outbox operation.
type CategoryChange struct {
	Category Category
	Op       ids.OpID
	Device   ids.DeviceID
}

// Node is an active category with its subcategories, in name order.
type Node struct {
	Category
	Subs []Category
}

// Place is where a product sits: the IDs of its category and, usually, a
// subcategory. Group is Unsorted for a product without one.
type Place struct {
	Group string
	Sub   string
}

// Key is how a place is stored: the deepest ID, or "" when not sorted.
func (p Place) Key() string {
	switch {
	case p.Sub != "":
		return p.Sub
	case p.Group == Unsorted:
		return ""
	}
	return p.Group
}

// Tree is an immutable view of the categories.
type Tree struct {
	all    map[ids.CategoryID]Category // every category, deleted ones too
	nodes  []Node
	byID   map[string]Place
	byText map[string]Place // lower-case name or "category>sub" → place
	label  map[string]string
}

// NewTree arranges categories. Deleted ones, and subcategories of deleted
// ones, are left out of everything but the lookup by ID in Category.
func NewTree(categories []Category) *Tree {
	t := &Tree{
		all:  make(map[ids.CategoryID]Category, len(categories)),
		byID: map[string]Place{}, byText: map[string]Place{}, label: map[string]string{},
	}
	for i := range categories {
		t.all[categories[i].ID] = categories[i]
	}
	sorted := slices.Clone(categories)
	slices.SortFunc(sorted, func(a, b Category) int {
		if n := strings.Compare(keyPart(a.Name), keyPart(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	for i := range sorted {
		if c := &sorted[i]; c.Active && c.Parent.IsZero() {
			t.addNode(c, sorted)
		}
	}
	// A subcategory can be typed on its own, unless a category or an
	// earlier subcategory already has that name.
	for _, n := range t.nodes {
		for i := range n.Subs {
			t.addText(Place{Group: n.ID.String(), Sub: n.Subs[i].ID.String()}, n.Subs[i].Name, n.Subs[i].NameMr)
		}
	}
	return t
}

func (t *Tree) addNode(c *Category, sorted []Category) {
	n := Node{Category: *c}
	top := Place{Group: c.ID.String()}
	t.byID[top.Group] = top
	t.label[top.Group] = c.Name
	t.addText(top, c.Name, c.NameMr)
	for i := range sorted {
		s := &sorted[i]
		if !s.Active || s.Parent != c.ID {
			continue
		}
		n.Subs = append(n.Subs, *s)
		p := Place{Group: top.Group, Sub: s.ID.String()}
		t.byID[p.Sub] = p
		t.label[p.Sub] = s.Name
		for _, g := range []string{c.Name, c.NameMr} {
			for _, name := range []string{s.Name, s.NameMr} {
				if g != "" && name != "" {
					t.byText[textKey(g+">"+name)] = p
				}
			}
		}
	}
	t.nodes = append(t.nodes, n)
}

func (t *Tree) addText(p Place, names ...string) {
	for _, name := range names {
		if k := textKey(name); k != "" {
			if _, taken := t.byText[k]; !taken {
				t.byText[k] = p
			}
		}
	}
}

// textKey folds a typed category, "Staples › Rice" or "staples/rice".
func textKey(s string) string {
	s = strings.NewReplacer("›", ">", "»", ">", "/", ">").Replace(s)
	parts := strings.Split(s, ">")
	for i := range parts {
		parts[i] = keyPart(parts[i])
	}
	return strings.Join(parts, ">")
}

// Nodes returns the active categories in name order.
func (t *Tree) Nodes() []Node { return t.nodes }

// Find reads a stored ID or a typed name. ok is false for text it does not
// know; "" is Unsorted.
func (t *Tree) Find(text string) (Place, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Place{Group: Unsorted}, true
	}
	if p, ok := t.byID[text]; ok {
		return p, true
	}
	p, ok := t.byText[textKey(text)]
	return p, ok
}

// Of returns where a product sits.
func (t *Tree) Of(p *Product) Place {
	if pl, ok := t.byID[p.Category]; ok {
		return pl
	}
	return Place{Group: Unsorted}
}

// Label names a place: "Staples › Rice", "Staples" or "".
func (t *Tree) Label(p Place) string {
	g := t.label[p.Group]
	if p.Sub == "" {
		return g
	}
	return g + " › " + t.label[p.Sub]
}

// SubLabel is the shortest name of a place, for a list row.
func (t *Tree) SubLabel(p Place) string {
	if p.Sub != "" {
		return t.label[p.Sub]
	}
	return t.label[p.Group]
}

// Tree returns the owner's categories as they are now.
func (c *Catalog) Tree() *Tree { return c.tree.Load() }

// CategoryInput is a category as the owner types it. Parent is used only
// for a new category: a category is not moved.
type CategoryInput struct {
	Parent ids.CategoryID
	Name   string
	NameMr string
}

// SaveCategory adds a category (id is zero) or renames one. Owner only.
func (c *Catalog) SaveCategory(ctx context.Context, actor auth.Actor, id ids.CategoryID, in CategoryInput) (Category, error) {
	if err := actor.RequireOwner(); err != nil {
		return Category{}, err
	}
	var errs FieldErrors
	name, err := cleanText(in.Name, MaxCategoryRunes, true)
	errs.Add(FieldName, err)
	nameMr, err := cleanText(in.NameMr, MaxCategoryRunes, false)
	errs.Add(FieldNameMr, err)
	if len(errs) > 0 {
		return Category{}, errs
	}
	c.write.Lock()
	defer c.write.Unlock()
	t := c.tree.Load()
	now := c.cfg.Now().UTC()
	cat, err := c.categoryToSave(t, id, in.Parent, now)
	if err != nil {
		return Category{}, err
	}
	if t.nameTaken(cat.ID, cat.Parent, name) {
		return Category{}, FieldErrors{{Field: FieldName, Err: ErrCategoryDuplicate}}
	}
	if !id.IsZero() && cat.Name == name && cat.NameMr == nameMr {
		return cat, nil
	}
	cat.Name, cat.NameMr, cat.UpdatedAt, cat.UpdatedBy = name, nameMr, now, actor.Person
	if err := c.commitCategories(ctx, t, []Category{cat}); err != nil {
		return Category{}, err
	}
	return cat, nil
}

func (c *Catalog) categoryToSave(t *Tree, id, parent ids.CategoryID, now time.Time) (Category, error) {
	if !id.IsZero() {
		if _, ok := t.byID[id.String()]; !ok {
			return Category{}, ErrNotFound
		}
		return t.all[id], nil
	}
	if !parent.IsZero() {
		if p, ok := t.byID[parent.String()]; !ok || p.Sub != "" {
			return Category{}, ErrNotFound
		}
	}
	if len(t.byID) >= MaxCategories {
		return Category{}, ErrTooManyCategories
	}
	nid, err := newID[ids.CategoryID](c.cfg.NewID)
	if err != nil {
		return Category{}, err
	}
	return Category{ID: nid, StoreID: c.cfg.Store, Parent: parent, Active: true, CreatedAt: now}, nil
}

// nameTaken reports whether another category beside this one has the name.
func (t *Tree) nameTaken(self, parent ids.CategoryID, name string) bool {
	k := keyPart(name)
	for id, other := range t.all {
		if id != self && other.Active && other.Parent == parent && keyPart(other.Name) == k {
			return true
		}
	}
	return false
}

// DeleteCategory removes a category and its subcategories. Their products
// stay, not sorted. Owner only.
func (c *Catalog) DeleteCategory(ctx context.Context, actor auth.Actor, id ids.CategoryID) error {
	if err := actor.RequireOwner(); err != nil {
		return err
	}
	c.write.Lock()
	defer c.write.Unlock()
	t := c.tree.Load()
	if _, ok := t.byID[id.String()]; !ok {
		return ErrNotFound
	}
	now := c.cfg.Now().UTC()
	var gone []Category
	for cid, cat := range t.all {
		if cat.Active && (cid == id || cat.Parent == id) {
			cat.Active, cat.UpdatedAt, cat.UpdatedBy = false, now, actor.Person
			gone = append(gone, cat)
		}
	}
	// Subcategories first, so no other device sees one without its parent.
	slices.SortFunc(gone, func(a, b Category) int {
		switch {
		case a.ID == id:
			return 1
		case b.ID == id:
			return -1
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	return c.commitCategories(ctx, t, gone)
}

// commitCategories saves and swaps in the new tree. The caller holds
// c.write.
func (c *Catalog) commitCategories(ctx context.Context, t *Tree, cats []Category) error {
	changes := make([]CategoryChange, len(cats))
	for i := range cats {
		op, err := newID[ids.OpID](c.cfg.NewID)
		if err != nil {
			return err
		}
		changes[i] = CategoryChange{Category: cats[i], Op: op, Device: c.cfg.Device}
	}
	if err := c.store.SaveCategories(ctx, changes); err != nil {
		return fmt.Errorf("save %d categories: %w", len(changes), err)
	}
	next := make(map[ids.CategoryID]Category, len(t.all)+len(cats))
	for id, cat := range t.all {
		next[id] = cat
	}
	for i := range cats {
		next[cats[i].ID] = cats[i]
	}
	list := make([]Category, 0, len(next))
	for _, cat := range next {
		list = append(list, cat)
	}
	c.tree.Store(NewTree(list))
	return nil
}
