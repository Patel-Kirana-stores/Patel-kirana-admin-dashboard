package voice

import (
	"strings"
	"unicode"
)

// fold writes a word the way it is matched: Latin letters, lower case,
// long vowels short ("pachaas" = "pachas", "teen" = "tin") and doubled
// letters single ("unnis" = "unis"). Digits stay.
func fold(word string) string {
	w := strings.ToLower(latin(word))
	r := strings.NewReplacer("aa", "a", "ee", "i", "ii", "i", "oo", "u", "uu", "u", "z", "j", "w", "v", "q", "k")
	w = r.Replace(w)
	var b strings.Builder
	var last rune
	for _, c := range w {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '.' {
			continue
		}
		if c == last && unicode.IsLetter(c) {
			continue
		}
		b.WriteRune(c)
		last = c
	}
	return b.String()
}

// sound folds further for comparing names, where spellings of the same
// sound vary ("Shree"/"Sri", "Bhavesh"/"Bavesh"): aspirates lose their h.
func sound(word string) string {
	w := fold(word)
	return strings.NewReplacer("chh", "ch", "kh", "k", "gh", "g", "jh", "j", "th", "t", "dh", "d",
		"ph", "f", "bh", "b", "sh", "s", "y", "i").Replace(w)
}

// units are number words in English, Hindi and Marathi, folded.
var units = table(map[string]float64{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
	"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19, "twenty": 20, "thirty": 30,
	"forty": 40, "fourty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
	// Hindi
	"ek": 1, "do": 2, "teen": 3, "char": 4, "chaar": 4, "paanch": 5, "panch": 5, "paach": 5, "chhah": 6, "chah": 6,
	"saat": 7, "aath": 8, "nau": 9, "das": 10, "gyarah": 11, "barah": 12, "terah": 13,
	"chaudah": 14, "pandrah": 15, "solah": 16, "satrah": 17, "atharah": 18, "unnis": 19,
	"bees": 20, "pachchees": 25, "pachees": 25, "tees": 30, "chaalis": 40, "chalis": 40, "pachaas": 50,
	"saath": 60, "sattar": 70, "assi": 80, "nabbe": 90, "pachattar": 75, "dedh": 1.5, "dhai": 2.5, "adhai": 2.5,
	// Marathi
	"don": 2, "saha": 6, "daha": 10, "akra": 11, "bara": 12, "tera": 13, "chauda": 14, "pandhra": 15,
	"sola": 16, "satra": 17, "athra": 18, "ekonis": 19, "vis": 20, "panchvis": 25, "pancvis": 25,
	"pannas": 50, "ainshi": 80, "navvad": 90,
})

// scales multiply what came before.
var scales = table(map[string]float64{
	"hundred": 100, "sau": 100, "so": 100, "shambhar": 100, "shanbhar": 100, "sambhar": 100,
	"thousand": 1000, "hazaar": 1000, "hajar": 1000, "lakh": 100000, "lac": 100000,
})

// The words that say what kind of entry it is, folded.
var (
	udhaarWords = set("udhar", "udhari", "udar", "udari", "odhar", "odhari", "udharo", "credit", "baki", "bakhi", "likho", "likh", "lihun", "lihi",
		"took", "taken", "take", "takes", "borrowed", "borrow", "owes", "owe", "liya", "liye", "ghetla", "ghetle",
		"ghetli", "nela", "nele", "neli")
	paidWords = set("jama", "mila", "mile", "mili", "milala", "milale", "milali", "received", "receive", "recieved",
		"paid", "payment", "vapas", "parat", "bharle", "bharla", "bharli", "dile", "dila", "aale", "ale", "got",
		"gave", "given", "returned", "return", "deposit", "deposited", "cleared", "pays")
	upiWords  = set("upi", "gpay", "googlepay", "google", "phonepe", "phonpe", "paytm", "online", "scan", "qr")
	cashWords = set("cash", "kash", "nakad", "nagad", "nagd", "nakd", "rokh", "rokad", "rokda", "rok")
	// stopWords carry no name: particles, currency and polite words.
	stopWords = set("ko", "ne", "ka", "ki", "ke", "se", "la", "na", "cha", "che", "chi", "he", "hai", "hain", "ahe",
		"rupaye", "rupay", "rupe", "rupaiya", "rupiya", "rupis", "rupiye", "rupiah", "rupees", "rupee", "rs", "ru", "inr", "rupya", "rupaya", "rupye", "aur", "and", "ani",
		"sathi", "from", "to", "of", "for", "by", "the", "a", "an", "me", "mein", "madhe", "madhye", "ji", "bhai",
		"bhau", "tai", "didi", "saheb", "sir", "madam", "please", "add", "entry", "khata", "khate", "diya", "diye",
		"di", "de", "kar", "karo", "kara", "pay", "pe", "par", "var", "only", "fakt", "sirf", "bas",
		"has", "have", "had", "is", "was", "are", "worth", "today", "aaj", "abhi", "saman", "samaan", "items", "item",
		"goods", "grocery", "kirana", "wala", "wale", "wali", "then", "phir", "next", "also", "bhi", "pan", "he", "she",
		"total", "amount", "rupaiye", "gaya", "gaye", "gayi", "le", "lo", "back", "on", "in", "at", "via", "through",
		"with", "it", "his", "her", "him", "i", "we", "my", "our", "money", "paise", "paisa", "pese")
)

func table(in map[string]float64) map[string]float64 {
	out := make(map[string]float64, len(in))
	for w, n := range in {
		out[fold(w)] = n
	}
	return out
}

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[fold(w)] = true
	}
	return m
}
