package whatsapp

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

// 13 Dec 2026, 21:10 IST is still 13 Dec in India although it is 15:40 UTC.
var at = time.Date(2026, 12, 13, 15, 40, 0, 0, time.UTC)

func TestText_EveryKindInBothLanguages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		lang Lang
		msg  Message
		want []string
	}{
		{"udhaar en", English, Message{Kind: KindUdhaar, Customer: "Ramesh Kumar", Amount: 32000, At: at, Note: "atta 10 kg", Balance: 156000},
			[]string{"Namaste Ramesh Kumar,", "₹320 added to your khata at Patel Kirana Stores on 13 Dec 2026 (atta 10 kg).", "Total due now: ₹1,560.", "Thank you."}},
		{"udhaar mr", Marathi, Message{Kind: KindUdhaar, Customer: "रमेश", Amount: 32000, At: at, Balance: 156000},
			[]string{"नमस्कार रमेश,", "13 डिसेंबर 2026 रोजी पटेल किराणा स्टोअर्स येथे तुमच्या खात्यात ₹320 उधारी नोंदवली.", "आता एकूण बाकी: ₹1,560.", "धन्यवाद."}},
		{"received cash en", English, Message{Kind: KindReceived, Customer: "A", Amount: 50000, At: at, Cash: true}, []string{"₹500 received by Patel Kirana Stores on 13 Dec 2026", "by cash.", "Your khata is fully paid."}},
		{"received upi en", English, Message{Kind: KindReceived, Customer: "A", Amount: 50000, At: at, Balance: -20000}, []string{"by UPI.", "You have ₹200 paid in advance."}},
		{"received cash mr", Marathi, Message{Kind: KindReceived, Customer: "A", Amount: 50000, At: at, Cash: true}, []string{"₹500 रोख मिळाले.", "तुमचे खाते पूर्ण भरले आहे."}},
		{"received upi mr", Marathi, Message{Kind: KindReceived, Customer: "A", Amount: 50000, At: at, Balance: -20000}, []string{"UPI द्वारे मिळाले", "तुमचे ₹200 आगाऊ जमा आहेत."}},
		{"opening en", English, Message{Kind: KindOpening, Customer: "A", Amount: 64000, At: at, Balance: 64000}, []string{"starts from our old book", "Total due now: ₹640."}},
		{"opening mr", Marathi, Message{Kind: KindOpening, Customer: "A", At: at, Balance: 64000}, []string{"जुन्या वहीतील बाकीपासून", "₹640"}},
		{"reversal en", English, Message{Kind: KindReversal, Customer: "A", Amount: 120000, At: at, Original: at.AddDate(0, 0, -4), Reason: "typed wrong", Balance: 5600},
			[]string{"Patel Kirana Stores corrected your khata on 13 Dec 2026: the ₹1,200 entry of 9 Dec 2026 is cancelled (typed wrong).", "₹56"}},
		{"reversal mr no reason", Marathi, Message{Kind: KindReversal, Customer: "A", Amount: 120000, At: at, Original: at.AddDate(0, 0, -4)}, []string{"9 डिसेंबर 2026 ची ₹1,200 ची नोंद रद्द केली."}},
		{"reminder en", English, Message{Kind: KindReminder, Customer: "A", At: at, Balance: 156000, Since: at.AddDate(0, -2, 0)},
			[]string{"A gentle reminder from Patel Kirana Stores: ₹1,560 is due on your khata since 13 Oct 2026. Please pay when you can."}},
		{"reminder mr no since", Marathi, Message{Kind: KindReminder, Customer: "A", At: at, Balance: 156000},
			[]string{"पटेल किराणा स्टोअर्स कडून आठवण: तुमच्या खात्यावर ₹1,560 बाकी आहे. सोयीनुसार भरावे."}},
		{"unknown language is English", Lang("hi"), Message{Kind: KindUdhaar, Customer: "A", Amount: 100, At: at}, []string{"Namaste A,"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Text(tt.lang, &tt.msg)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("Text() =\n%s\nmissing %q", got, w)
				}
			}
		})
	}
}

func TestText_AlwaysNamesTheShop(t *testing.T) {
	t.Parallel()
	for _, k := range []Kind{KindUdhaar, KindReceived, KindOpening, KindReversal, KindReminder} {
		m := Message{Kind: k, Customer: "A", Amount: 100, At: at, Balance: 100}
		if en := Text(English, &m); !strings.Contains(en, ShopName) {
			t.Errorf("%s en lacks the shop name: %s", k, en)
		}
		if mr := Text(Marathi, &m); !strings.Contains(mr, ShopNameMr) {
			t.Errorf("%s mr lacks the shop name: %s", k, mr)
		}
	}
}

func TestLink(t *testing.T) {
	t.Parallel()
	text := "Namaste A,\n₹320 & 50% + more?"
	got, err := Link("9000000101", text)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "https://wa.me/919000000101?text=") || strings.Contains(got, "+") || strings.Contains(got, " ") {
		t.Fatalf("Link() = %s", got)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if back := u.Query().Get("text"); back != text {
		t.Fatalf("text round trip = %q, want %q", back, text)
	}
	for _, bad := range []string{"", "900000010", "90000001012", "90000a0101"} {
		if _, err := Link(bad, text); !errors.Is(err, ErrNoPhone) {
			t.Errorf("Link(%q) err = %v, want ErrNoPhone", bad, err)
		}
	}
}

func TestEnumsValid(t *testing.T) {
	t.Parallel()
	if !English.Valid() || !Marathi.Valid() || Lang("hi").Valid() {
		t.Error("Lang.Valid wrong")
	}
	for _, k := range []Kind{KindUdhaar, KindReceived, KindOpening, KindReversal, KindReminder} {
		if !k.Valid() {
			t.Errorf("%s not valid", k)
		}
	}
	if Kind("statement").Valid() {
		t.Error("unknown kind valid")
	}
}

func TestText_ThanksOnce(t *testing.T) {
	t.Parallel()
	for _, k := range []Kind{KindUdhaar, KindReceived, KindOpening, KindReversal, KindReminder} {
		m := Message{Kind: k, Customer: "A", Amount: 100, At: at, Cash: true}
		if n := strings.Count(Text(English, &m), "Thank"); n != 1 {
			t.Errorf("%s en says thanks %d times", k, n)
		}
		if n := strings.Count(Text(Marathi, &m), "धन्यवाद"); n != 1 {
			t.Errorf("%s mr says thanks %d times", k, n)
		}
	}
}
