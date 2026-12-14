package voice

import (
	"slices"
	"strings"
	"testing"
)

func TestLatin(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"रमेश": "ramesh", "सुनीता": "suniitaa", "पचास": "pachaas", "उधार": "udhaar", "हज़ार": "hazaar",
		"५०": "50", "दो सौ": "do sau", "श्रीकांत": "shriikaant", "रुपये।": "rupaye ", "Ramesh": "Ramesh",
		"दुःख": "duhkh", "फ़ोन": "fon",
	} {
		if got := latin(in); got != want {
			t.Errorf("latin(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want Heard
	}{
		{"Ramesh ko 50 udhaar", Heard{Name: "Ramesh", Rupees: 50, Kind: KindUdhaar}},
		{"Ramesh Kumar 50 rupaye udhaar", Heard{Name: "Ramesh Kumar", Rupees: 50, Kind: KindUdhaar}},
		{"Sunita do sau UPI mila", Heard{Name: "Sunita", Rupees: 200, Kind: KindReceived, Method: MethodUPI}},
		{"Sunita two hundred received UPI.", Heard{Name: "Sunita", Rupees: 200, Kind: KindReceived, Method: MethodUPI}},
		{"रमेश पचास उधार", Heard{Name: "ramesh", Rupees: 50, Kind: KindUdhaar}},
		{"रमेश ५० रुपये उधार", Heard{Name: "ramesh", Rupees: 50, Kind: KindUdhaar}},
		{"Gurpreet 1,200 jama cash", Heard{Name: "Gurpreet", Rupees: 1200, Kind: KindReceived, Method: MethodCash}},
		{"Pooja ek hazaar do sau pachaas udhaar", Heard{Name: "Pooja", Rupees: 1250, Kind: KindUdhaar}},
		{"Deepak dedh sau", Heard{Name: "Deepak", Rupees: 150}},
		{"Ramesh ₹99.50 credit", Heard{Name: "Ramesh", Rupees: 99.5, Kind: KindUdhaar}},
		{"Rameshla pannas rupaye rokh dile", Heard{Name: "Rameshla", Rupees: 50, Kind: KindReceived, Method: MethodCash}},
		{"Sunita 500 GPay", Heard{Name: "Sunita", Rupees: 500, Kind: KindReceived, Method: MethodUPI}},
		{"50rs Ramesh", Heard{Name: "Ramesh", Rupees: 50}},
		{"Ramesh 2 lakh", Heard{Name: "Ramesh", Rupees: 200000}},
		{"", Heard{}},
		{"Ramesh 50 aur Sunita 20", Heard{Name: "Ramesh", Rupees: 50}},
		{"Ramesh took 330 udhaar", Heard{Name: "Ramesh", Rupees: 330, Kind: KindUdhaar}},
		{"Ramesh has taken 330 rupees of udhaar today", Heard{Name: "Ramesh", Rupees: 330, Kind: KindUdhaar}},
		{"Sunita gave 200 rupees on UPI", Heard{Name: "Sunita", Rupees: 200, Kind: KindReceived, Method: MethodUPI}},
		{"Ramesh ne 330 ka saman liya", Heard{Name: "Ramesh", Rupees: 330, Kind: KindUdhaar}},
	}
	for _, tc := range tests {
		if got := Parse(tc.in); got != tc.want {
			t.Errorf("Parse(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

func TestParseAll(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want []Heard
	}{
		{"Ramesh took 330 udhaar, Sunita paid 200 UPI. Gurpreet 1,200 cash jama", []Heard{
			{Name: "Ramesh", Rupees: 330, Kind: KindUdhaar},
			{Name: "Sunita", Rupees: 200, Kind: KindReceived, Method: MethodUPI},
			{Name: "Gurpreet", Rupees: 1200, Kind: KindReceived, Method: MethodCash},
		}},
		{"Ramesh Kumar 50 udhaar aur Pooja do sau pachaas udhaar", []Heard{
			{Name: "Ramesh Kumar", Rupees: 50, Kind: KindUdhaar},
			{Name: "Pooja", Rupees: 250, Kind: KindUdhaar},
		}},
		// the same person, then a different kind
		{"Ramesh took 330 and paid 100 cash", []Heard{
			{Name: "Ramesh", Rupees: 330, Kind: KindUdhaar},
			{Name: "Ramesh", Rupees: 100, Kind: KindReceived, Method: MethodCash},
		}},
		{"Ramesh 50 udhaar 20 udhaar", []Heard{
			{Name: "Ramesh", Rupees: 50, Kind: KindUdhaar},
			{Name: "Ramesh", Rupees: 20, Kind: KindUdhaar},
		}},
		{"Sunita 100 UPI, 50 cash", []Heard{
			{Name: "Sunita", Rupees: 100, Kind: KindReceived, Method: MethodUPI},
			{Name: "Sunita", Rupees: 50, Method: MethodCash},
		}},
		{"50 Ramesh udhaar", []Heard{{Name: "Ramesh", Rupees: 50, Kind: KindUdhaar}}},
		{"udhaar", nil},
		// misheard by the speech service
		{"Sunita Mishra took 200 rupis odhaar.", []Heard{{Name: "Sunita Mishra", Rupees: 200, Kind: KindUdhaar}}},
		{"Ramesh 50 udhar, Sunita 20 jamaa", []Heard{
			{Name: "Ramesh", Rupees: 50, Kind: KindUdhaar},
			{Name: "Sunita", Rupees: 20, Kind: KindReceived},
		}},
		{"Ramesh 50 udhaar, thank you", []Heard{{Name: "Ramesh", Rupees: 50, Kind: KindUdhaar}}},
		{"Ramesh 50 rupaiya udhaari", []Heard{{Name: "Ramesh", Rupees: 50, Kind: KindUdhaar}}},
		{"रमेश पचास उधार, सुनीता सौ जमा", []Heard{
			{Name: "ramesh", Rupees: 50, Kind: KindUdhaar},
			{Name: "suniitaa", Rupees: 100, Kind: KindReceived},
		}},
	}
	for _, tc := range tests {
		if got := ParseAll(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("ParseAll(%q) =\n%+v, want\n%+v", tc.in, got, tc.want)
		}
	}
	if n := len(ParseAll(strings.Repeat("Ramesh 5 udhaar ", MaxEntries+5))); n != MaxEntries {
		t.Errorf("entries = %d, want at most %d", n, MaxEntries)
	}
}

func TestMatch(t *testing.T) {
	t.Parallel()
	cands := []Candidate{
		{"1", "Ramesh Kumar"}, {"2", "Sunita Sharma"}, {"3", "Shrikant Joshi"}, {"4", "Pooja Verma"},
		{"5", "Ramesh Patel"}, {"6", "Gurpreet Singh"}, {"7", ""},
	}
	pick := func(heard string) string {
		c, ok := Pick(Match(heard, cands))
		if !ok {
			return "?"
		}
		return c.ID
	}
	for heard, want := range map[string]string{
		"Sunita": "2", "sunitaa": "2", "सुनीता": "2", "Shrikant": "3", "Srikant": "3", "श्रीकांत": "3",
		"Ramesh Kumar": "1", "Ramesh Patel": "5", "Ramesh": "?", "Gurprit": "6", "Pooja": "4",
		"Sunitaji": "2", "Rameshla Kumar": "1", "Mohan": "?", "": "?",
		"Sunita bhabhi": "2", "corner Gurpreet": "6", "Ramesh Patel ji": "5",
	} {
		if got := pick(heard); got != want {
			t.Errorf("pick(%q) = %s, want %s (ranked %v)", heard, got, want, Match(heard, cands))
		}
	}
	if r := Match("Ramesh", cands); len(r) < 2 || r[0].Name != "Ramesh Kumar" {
		t.Errorf("both Rameshes listed, by name: %v", r)
	}
}
