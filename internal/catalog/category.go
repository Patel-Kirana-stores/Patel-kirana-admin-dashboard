package catalog

import (
	"errors"
	"strings"
)

// ErrCategoryUnknown means a product's category is not one of the shelves
// the app knows.
var ErrCategoryUnknown = errors.New("catalog: unknown category")

// A product sits on one shelf of the shop: a category ("staples") and,
// usually, a subcategory in it ("staples/rice"). The list is built in, the
// same in every shop, so helpers never have to invent one and the Prices
// list can be browsed shelf by shelf (DESIGN.md §6.2, ADR 0006).
//
// Product.Category stores the key: "staples/rice", "staples", or "" for a
// product nobody has sorted yet. Older free text is read by label or key
// ("Staples", "Rice"); text that matches neither still meant something to
// the owner, so the product goes where its name suggests (see Of).

// Group is a top-level category.
type Group struct {
	Key   string
	Label string
	Subs  []Sub
}

// Sub is a subcategory. Words and Brands are already normalised (lower
// case) and suggest the subcategory for a product that mentions them. A
// brand weighs more than a word, because "Parachute oil" is hair oil, not
// cooking oil; so only brands that make one kind of thing are listed
// (not Fortune, which makes rice, atta and oil). A keyword may be two
// words ("dairy milk").
type Sub struct {
	Key    string
	Label  string
	Words  []string
	Brands []string
}

// Unsorted is the filter key for products without a category.
const Unsorted = "none"

// Groups returns the built-in categories in shelf order. Each call builds
// a fresh copy, so callers may keep or change it.
func Groups() []Group {
	return []Group{
		{Key: "staples", Label: "Staples", Subs: []Sub{
			{Key: "atta", Label: "Atta and flour", Words: []string{"atta", "aata", "maida", "besan", "sooji", "suji", "rava", "flour", "आटा", "मैदा", "बेसन"}, Brands: []string{"aashirvaad", "pillsbury"}},
			{Key: "rice", Label: "Rice and poha", Words: []string{"rice", "chawal", "basmati", "poha", "murmura", "चावल"}, Brands: []string{"india gate", "daawat"}},
			{Key: "dal", Label: "Dal and pulses", Words: []string{"dal", "daal", "toor", "arhar", "moong", "masoor", "chana", "urad", "rajma", "lobia", "pulses", "दाल"}},
			{Key: "oil", Label: "Oil and ghee", Words: []string{"oil", "tel", "ghee", "refined", "vanaspati", "तेल", "घी"}, Brands: []string{"saffola", "dhara", "dalda"}},
			{Key: "sugar-salt", Label: "Sugar, salt and jaggery", Words: []string{"sugar", "cheeni", "chini", "salt", "namak", "gud", "jaggery", "नमक", "चीनी"}},
			{Key: "spices", Label: "Masala and spices", Words: []string{"masala", "haldi", "turmeric", "mirch", "chilli", "chili", "jeera", "dhania", "coriander", "hing", "rai", "methi", "spice", "मसाला"}, Brands: []string{"mdh", "everest", "catch"}},
			{Key: "dry-fruits", Label: "Dry fruits", Words: []string{"kaju", "cashew", "badam", "almond", "kishmish", "raisin", "khajur", "dates", "walnut", "akhrot"}},
		}},
		{Key: "packaged", Label: "Packaged food", Subs: []Sub{
			{Key: "biscuits", Label: "Biscuits and rusk", Words: []string{"biscuit", "cookie", "rusk", "toast", "cracker"}, Brands: []string{"parle", "britannia", "sunfeast", "oreo", "good day", "marie"}},
			{Key: "snacks", Label: "Namkeen and chips", Words: []string{"namkeen", "chips", "bhujia", "mixture", "snack", "wafers"}, Brands: []string{"haldiram", "lays", "kurkure", "bingo", "balaji"}},
			{Key: "noodles", Label: "Noodles and pasta", Words: []string{"noodles", "pasta", "vermicelli", "sevai", "macaroni"}, Brands: []string{"maggi", "yippee", "top ramen"}},
			{Key: "breakfast", Label: "Breakfast and cereal", Words: []string{"cornflakes", "oats", "muesli", "cereal", "flakes"}, Brands: []string{"kelloggs", "quaker"}},
			{Key: "sauces", Label: "Sauce, jam and pickle", Words: []string{"ketchup", "sauce", "jam", "pickle", "achar", "mayonnaise", "honey", "vinegar"}, Brands: []string{"kissan", "maggi sauce"}},
			{Key: "sweets", Label: "Chocolate and sweets", Words: []string{"chocolate", "toffee", "candy", "sweets", "mithai"}, Brands: []string{"cadbury", "dairy milk", "kitkat", "5 star", "munch", "perk"}},
		}},
		{Key: "drinks", Label: "Beverages", Subs: []Sub{
			{Key: "tea", Label: "Tea", Words: []string{"tea", "chai", "chaipatti", "चाय"}, Brands: []string{"tata tea", "red label", "taj mahal", "wagh bakri"}},
			{Key: "coffee", Label: "Coffee", Words: []string{"coffee"}, Brands: []string{"nescafe", "bru"}},
			{Key: "cold-drinks", Label: "Cold drinks", Words: []string{"cola", "soda", "cold drink", "soft drink"}, Brands: []string{"pepsi", "coca cola", "coke", "sprite", "thums up", "limca", "fanta", "mountain dew", "7up"}},
			{Key: "juice", Label: "Juice", Words: []string{"juice", "nectar"}, Brands: []string{"frooti", "maaza", "tropicana", "paper boat"}},
			{Key: "health-drinks", Label: "Health drinks", Words: []string{"health drink"}, Brands: []string{"horlicks", "bournvita", "boost", "complan", "protinex"}},
			{Key: "water", Label: "Water", Words: []string{"water", "mineral"}, Brands: []string{"bisleri", "kinley", "aquafina"}},
		}},
		{Key: "dairy", Label: "Dairy, bread and eggs", Subs: []Sub{
			{Key: "milk", Label: "Milk", Words: []string{"milk", "doodh", "दूध"}, Brands: []string{"amul taaza", "amul gold", "mother dairy"}},
			{Key: "curd-paneer", Label: "Curd and paneer", Words: []string{"curd", "dahi", "paneer", "lassi", "chaas", "buttermilk", "malai"}},
			{Key: "butter-cheese", Label: "Butter and cheese", Words: []string{"butter", "makhan", "cheese"}},
			{Key: "bread-eggs", Label: "Bread and eggs", Words: []string{"bread", "pav", "bun", "egg", "eggs", "anda"}, Brands: []string{"harvest gold"}},
		}},
		{Key: "personal", Label: "Personal care", Subs: []Sub{
			{Key: "soap", Label: "Soap and body wash", Words: []string{"soap", "body wash", "bodywash", "handwash", "hand wash"}, Brands: []string{"lifebuoy", "lux", "dettol", "santoor", "dove", "cinthol", "pears", "hamam"}},
			{Key: "hair", Label: "Hair care", Words: []string{"shampoo", "conditioner", "hair oil", "hair"}, Brands: []string{"parachute", "clinic plus", "head shoulders", "dabur amla", "sunsilk", "bajaj almond"}},
			{Key: "oral", Label: "Toothpaste and brush", Words: []string{"toothpaste", "toothbrush", "tooth", "manjan"}, Brands: []string{"colgate", "pepsodent", "close up", "closeup", "sensodyne", "dabur red"}},
			{Key: "skin", Label: "Skin and face", Words: []string{"cream", "lotion", "face wash", "facewash", "talc", "moisturiser"}, Brands: []string{"ponds", "vaseline", "nivea", "boroplus"}},
			{Key: "shaving", Label: "Shaving", Words: []string{"razor", "blade", "shaving"}, Brands: []string{"gillette"}},
			{Key: "feminine", Label: "Sanitary pads", Words: []string{"pads", "sanitary", "napkin"}, Brands: []string{"whisper", "stayfree", "sofy"}},
		}},
		{Key: "household", Label: "Household", Subs: []Sub{
			{Key: "detergent", Label: "Detergent", Words: []string{"detergent", "washing powder", "washing"}, Brands: []string{"surf excel", "surf", "ariel", "tide", "rin", "wheel", "nirma", "ghadi"}},
			{Key: "dishwash", Label: "Dishwash", Words: []string{"dishwash", "dish wash", "utensil", "scrubber"}, Brands: []string{"vim", "pril", "exo"}},
			{Key: "cleaners", Label: "Floor and toilet cleaners", Words: []string{"phenyl", "cleaner", "floor", "toilet", "disinfectant"}, Brands: []string{"harpic", "lizol", "colin", "domex"}},
			{Key: "daily", Label: "Pooja and daily needs", Words: []string{"agarbatti", "dhoop", "camphor", "kapur", "kapoor", "matchbox", "matches", "candle", "battery", "bulb", "mosquito", "coil"}, Brands: []string{"good knight", "all out", "mortein", "cycle", "eveready"}},
		}},
		{Key: "baby", Label: "Baby care", Subs: []Sub{
			{Key: "diapers", Label: "Diapers and wipes", Words: []string{"diaper", "diapers", "wipes", "pants"}, Brands: []string{"pampers", "huggies", "mamypoko"}},
			{Key: "baby-food", Label: "Baby food", Words: []string{"baby food"}, Brands: []string{"cerelac", "lactogen", "nan pro"}},
		}},
		{Key: "other", Label: "Other", Subs: nil},
	}
}

// Place is where a stored category puts a product: its group and
// subcategory keys, or Unsorted.
type Place struct {
	Group string
	Sub   string
}

// Key returns the stored form: "staples/rice", "staples" or "".
func (p Place) Key() string {
	switch {
	case p.Group == "" || p.Group == Unsorted:
		return ""
	case p.Sub == "":
		return p.Group
	default:
		return p.Group + "/" + p.Sub
	}
}

// Shelves reads stored categories and names them. Build one with
// NewShelves and reuse it for a whole list or import.
type Shelves struct {
	groups []Group
	byText map[string]Place // lower-case key or label → place
	label  map[string]string
}

// NewShelves returns a Shelves over the built-in categories.
func NewShelves() *Shelves {
	s := &Shelves{groups: Groups(), byText: map[string]Place{}, label: map[string]string{}}
	for _, g := range s.groups {
		gp := Place{Group: g.Key}
		s.byText[g.Key], s.byText[strings.ToLower(g.Label)] = gp, gp
		s.label[g.Key] = g.Label
		for _, sub := range g.Subs {
			p := Place{Group: g.Key, Sub: sub.Key}
			s.byText[g.Key+"/"+sub.Key] = p
			s.byText[strings.ToLower(g.Label+" > "+sub.Label)] = p
			for _, alone := range []string{strings.ToLower(sub.Label), sub.Key} {
				if _, taken := s.byText[alone]; !taken {
					s.byText[alone] = p
				}
			}
			s.label[g.Key+"/"+sub.Key] = sub.Label
		}
	}
	return s
}

// Groups returns the categories this Shelves knows, in shelf order.
func (s *Shelves) Groups() []Group { return s.groups }

// Find reads a stored or typed category: a key ("staples/rice"), a label
// ("Rice and poha", "Staples"), or "Staples > Rice and poha" (› works
// too). ok is false for text it does not know; "" is Unsorted.
func (s *Shelves) Find(text string) (Place, bool) {
	t := strings.ToLower(strings.TrimSpace(text))
	if t == "" {
		return Place{Group: Unsorted}, true
	}
	t = strings.Join(strings.Fields(strings.NewReplacer("›", ">", "»", ">", "/", ">").Replace(t)), " ")
	t = strings.ReplaceAll(strings.ReplaceAll(t, " >", ">"), "> ", ">")
	if p, ok := s.byText[t]; ok {
		return p, true
	}
	if g, sub, cut := strings.Cut(t, ">"); cut {
		if p, ok := s.byText[g+"/"+sub]; ok {
			return p, true
		}
		if p, ok := s.byText[strings.ReplaceAll(t, ">", " > ")]; ok {
			return p, true
		}
	}
	return Place{}, false
}

// Of returns where a product sits. A category this app never wrote (free
// text from before shelves, or a CSV) puts it where its name suggests, or
// on Other: the owner did sort it, so it is not shown as unsorted.
func (s *Shelves) Of(p *Product) Place {
	if pl, ok := s.Find(p.Category); ok {
		return pl
	}
	if pl := s.Suggest(p.Name, p.Brand, p.Aliases); pl.Group != Unsorted {
		return pl
	}
	return Place{Group: "other"}
}

// Label names a place: "Staples › Rice and poha", "Staples" or "".
func (s *Shelves) Label(p Place) string {
	if p.Group == Unsorted || p.Group == "" {
		return ""
	}
	g := s.label[p.Group]
	if p.Sub == "" {
		return g
	}
	return g + " › " + s.label[p.Group+"/"+p.Sub]
}

// SubLabel names only the subcategory, or the group when there is none.
func (s *Shelves) SubLabel(p Place) string {
	if p.Sub != "" {
		return s.label[p.Group+"/"+p.Sub]
	}
	return s.label[p.Group]
}

// Suggest guesses the shelf for a product from its name, brand and local
// names, for the owner to confirm (PRD F1). It returns Unsorted when
// nothing matches. Words in the name count most, then local names, then
// the brand; ties go to the earlier shelf.
func (s *Shelves) Suggest(name, brand string, aliases []string) Place {
	type source struct {
		words  []string
		weight int
	}
	srcs := []source{{tokens(normalize(name), nil), 3}, {tokens(normalize(brand), nil), 1}}
	for _, a := range aliases {
		srcs = append(srcs, source{tokens(normalize(a), nil), 2})
	}
	best, bestScore := Place{Group: Unsorted}, 0
	for _, g := range s.groups {
		for _, sub := range g.Subs {
			score := 0
			for _, src := range srcs {
				score += src.weight * (wordWeight*matches(src.words, sub.Words) + brandWeight*matches(src.words, sub.Brands))
			}
			if score > bestScore {
				best, bestScore = Place{Group: g.Key, Sub: sub.Key}, score
			}
		}
	}
	return best
}

// How much a matching word and a matching brand count in Suggest.
const (
	wordWeight  = 2
	brandWeight = 3
)

// matches counts the keywords found in words. A keyword of two or more
// words must appear in order; a single keyword of 4+ letters also matches
// the start of a longer word ("biscuit" in "biscuits").
func matches(words, keywords []string) int {
	n := 0
	for _, k := range keywords {
		if containsPhrase(words, strings.Fields(k)) {
			n++
		}
	}
	return n
}

func containsPhrase(words, phrase []string) bool {
	if len(phrase) == 0 || len(phrase) > len(words) {
		return false
	}
	for i := 0; i+len(phrase) <= len(words); i++ {
		ok := true
		for j, p := range phrase {
			w := words[i+j]
			if w != p && (len(phrase) > 1 || len([]rune(p)) < 4 || !strings.HasPrefix(w, p)) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
