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
		"५०": "50", "दो सौ": "do sau", "श्रीकांत": "shriikaant", "रुपये।": "rupye ",
		"सुरेशनी": "sureshnii", "पटेलचे": "patelche", "कांबळेचे": "kaanbleche", "दोनशे": "donshe",
		"अमरनाथ": "amarnaath", "कमल": "kamal", "शंभर": "shanbhar", "घेतलं": "ghetlan", "Ramesh": "Ramesh",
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
		{"Sunita, she paid 200", []Heard{{Name: "Sunita", Rupees: 200, Kind: KindReceived}}},
		{"Ramesh 50, Uddhav 100", []Heard{{Name: "Ramesh", Rupees: 50}, {Name: "Uddhav", Rupees: 100}}},
		// Marathi
		{"कांबळेचे 200 रुपये मांडा किंवा पटेलचे 200 रुपये मांडा", []Heard{
			{Name: "kaanbleche", Rupees: 200, Kind: KindUdhaar},
			{Name: "patelche", Rupees: 200, Kind: KindUdhaar},
		}},
		{"सुरेशनी 200 रुपयाचं उधार घेतलं.", []Heard{{Name: "sureshnii", Rupees: 200, Kind: KindUdhaar}}},
		{"सुरेशने दोनशे रुपयांचं उधार घेतलं", []Heard{{Name: "sureshne", Rupees: 200, Kind: KindUdhaar}}},
		{"सुनीताने 500 रुपये जमा केले UPI ने", []Heard{{Name: "suniitaane", Rupees: 500, Kind: KindReceived, Method: MethodUPI}}},
		{"पाटलांचे अडीचशे रुपये खात्यावर मांडा", []Heard{{Name: "paatlaanche", Rupees: 250, Kind: KindUdhaar}}},
		{"जाधवांकडून साडेतीनशे रुपये रोख आले", []Heard{{Name: "jaadhvaankduun", Rupees: 350, Kind: KindReceived, Method: MethodCash}}},
		{"शिंदे दीड हजार मांडा, गायकवाड पंचाहत्तर रुपये फोनपे, कदम चौऱ्याहत्तर, खरात चौर्\u200dयाहत्तर", []Heard{
			{Name: "shinde", Rupees: 1500, Kind: KindUdhaar},
			{Name: "gaayakvaad", Rupees: 75, Kind: KindReceived, Method: MethodUPI},
			{Name: "kadam", Rupees: 74},
			{Name: "kharaat", Rupees: 74},
		}},
		{"मोरेंचे दोन हजार पाचशे मांडा", []Heard{{Name: "morenche", Rupees: 2500, Kind: KindUdhaar}}},
		{"पवार पावणेदोनशे दिले", []Heard{{Name: "pavaar", Rupees: 175, Kind: KindReceived}}},
		{"पटेलांचे 200 रुपये आले", []Heard{{Name: "patelaanche", Rupees: 200, Kind: KindReceived}}},
		{"पटेलांचे 200 रुपये आले आणि कांबळ्यांचे 300 मांडा", []Heard{
			{Name: "patelaanche", Rupees: 200, Kind: KindReceived},
			{Name: "kaanbalyaanche", Rupees: 300, Kind: KindUdhaar},
		}},
		// Marathi in English letters, as the prompt asks for
		{"Kamble che 200 rupaye manda, Patil ni 500 dile", []Heard{
			{Name: "Kamble", Rupees: 200, Kind: KindUdhaar},
			{Name: "Patil", Rupees: 500, Kind: KindReceived},
		}},
		{"Kambleche 200 rupaye manda kinva Patelche 200 rupaye manda", []Heard{
			{Name: "Kambleche", Rupees: 200, Kind: KindUdhaar},
			{Name: "Patelche", Rupees: 200, Kind: KindUdhaar},
		}},
		{"Suresh ne donshe rupayache udhaar ghetla", []Heard{{Name: "Suresh", Rupees: 200, Kind: KindUdhaar}}},
		{"Jadhavankadun sadetinshe rupaye rokh ale", []Heard{{Name: "Jadhavankadun", Rupees: 350, Kind: KindReceived, Method: MethodCash}}},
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

func TestMatch_Marathi(t *testing.T) {
	t.Parallel()
	cands := []Candidate{{"1", "Suresh Patil"}, {"2", "Sunita Mishra"}, {"3", "Ganesh Kamble"}, {"4", "Ravi Patel"},
		{"5", "Mahesh Jadhav"}, {"6", "Anil More"}, {"7", "Kiran Pawar"}}
	for heard, want := range map[string]string{
		"कांबळेचे": "Ganesh Kamble", "कांबळ्याचे": "Ganesh Kamble", "पटेलचे": "Ravi Patel", "सुरेशनी": "Suresh Patil",
		"सुरेशने": "Suresh Patil", "जाधवांकडून": "Mahesh Jadhav", "मोरेंचे": "Anil More", "पवारांचे": "Kiran Pawar",
		"सुनीताने": "Sunita Mishra", "पटेलला": "Ravi Patel", "पटेलांचे": "Ravi Patel", "कांबळ्यांचे": "Ganesh Kamble", "Kambleche": "Ganesh Kamble", "Jadhavankadun": "Mahesh Jadhav",
		"Pawaranche": "Kiran Pawar", "Sureshni": "Suresh Patil",
	} {
		name := Parse(heard + " 200").Name
		got, sure := Pick(Match(name, cands))
		if !sure || got.Name != want {
			t.Errorf("%s (%q) → %q sure=%v, want %s; ranked %v", heard, name, got.Name, sure, want, Match(name, cands))
		}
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
