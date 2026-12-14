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
	return strings.NewReplacer("nb", "mb", "np", "mp", "chh", "ch", "kh", "k", "gh", "g", "jh", "j", "th", "t", "dh", "d",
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
}, marathiNumbers())

// scales multiply what came before.
var scales = table(map[string]float64{
	"hundred": 100, "sau": 100, "so": 100, "shambhar": 100, "shanbhar": 100, "sambhar": 100,
	"thousand": 1000, "hazaar": 1000, "hajar": 1000, "lakh": 100000, "lac": 100000, "शे": 100,
})

// The words that say what kind of entry it is, folded.
var (
	udhaarWords = set("udhar", "udhari", "udar", "udari", "odhar", "odhari", "udharo", "credit", "baki", "bakhi", "likho", "likh", "lihun", "lihi",
		"took", "taken", "take", "takes", "borrowed", "borrow", "owes", "owe", "liya", "liye", "ghetla", "ghetle",
		"ghetli", "nela", "nele", "neli",
		// Marathi: "कांबळेचे 200 रुपये मांडा"
		"मांडा", "मांड", "मांडून", "मांडले", "मांडलं", "मांडला", "मांडली", "मांडलेत", "मांडतो", "मांडते", "मांडायचे",
		"लिहा", "लिही", "लिहून", "लिहिले", "लिहिलं", "लिहायचे", "घेतलं", "घेतले", "घेतला", "घेतली", "घेतलेत",
		"नेलं", "नेले", "नेला", "नेली", "उधार", "उधारी", "उधारीत", "बाकी", "उचल", "उचलले")
	paidWords = set("jama", "mila", "mile", "mili", "milala", "milale", "milali", "received", "receive", "recieved",
		"paid", "payment", "vapas", "parat", "bharle", "bharla", "bharli", "dile", "dila", "aale", "ale", "got",
		"gave", "given", "returned", "return", "deposit", "deposited", "cleared", "pays",
		// Marathi: "पटेलनी 500 रुपये दिले", "कांबळेकडून 200 आले"
		"दिले", "दिलं", "दिला", "दिली", "दिलेत", "भरले", "भरलं", "भरला", "भरली", "भरलेत", "जमा", "मिळाले", "मिळालं",
		"मिळाला", "मिळाली", "आले", "आलं", "आला", "आली", "परत", "फेडले", "फेडलं", "फेडला", "वसूल", "चुकते")
	upiWords = set("upi", "gpay", "googlepay", "google", "phonepe", "phonpe", "paytm", "online", "scan", "qr",
		"यूपीआय", "युपीआय", "यूपीआई", "युपीआई", "फोनपे", "फोनपेवर", "गूगलपे", "गुगलपे", "गूगल", "गुगल", "पेटीएम", "ऑनलाइन",
		"ऑनलाईन", "स्कॅन")
	cashWords = set("cash", "kash", "nakad", "nagad", "nagd", "nakd", "rokh", "rokad", "rokda", "rok",
		"कॅश", "कॅशने", "रोख", "रोखीने", "रोकड", "रोख्याने", "नगद")
	// stopWords carry no name: particles, currency and polite words.
	stopWords = set("ko", "ne", "ka", "ki", "ke", "se", "la", "na", "cha", "che", "chi", "he", "hai", "hain", "ahe",
		"rupaye", "rupay", "rupe", "rupaiya", "rupiya", "rupis", "rupiye", "rupiah", "rupees", "rupee", "rs", "ru", "inr", "rupya", "rupaya", "rupye", "aur", "and", "ani",
		"sathi", "from", "to", "of", "for", "by", "the", "a", "an", "me", "mein", "madhe", "madhye", "ji", "bhai",
		"bhau", "tai", "didi", "saheb", "sir", "madam", "please", "add", "entry", "khata", "khate", "diya", "diye",
		"di", "de", "kar", "karo", "kara", "pay", "pe", "par", "var", "only", "fakt", "sirf", "bas",
		"has", "have", "had", "is", "was", "are", "worth", "today", "aaj", "abhi", "saman", "samaan", "items", "item",
		"goods", "grocery", "kirana", "wala", "wale", "wali", "then", "phir", "next", "also", "bhi", "pan", "he", "she",
		"total", "amount", "rupaiye", "gaya", "gaye", "gayi", "le", "lo", "back", "on", "in", "at", "via", "through",
		"with", "it", "his", "her", "him", "i", "we", "my", "our", "money", "paise", "paisa", "pese",
		// Marathi
		"रुपये", "रुपया", "रुपयाचे", "रुपयांचे", "रुपयाचं", "रुपयांचं", "रुपयाची", "रुपयांची", "रुपयाचा", "रुपयांचा",
		"रुपयाच्या", "रुपयांच्या", "रु", "रू", "करा", "कर", "केले", "केलं", "केला", "केली", "केलेत", "करून", "ठेवा", "ठेव",
		"टाका", "टाक", "आहे", "आहेत", "होते", "झाले", "झालं", "आणि", "व", "किंवा", "पण", "हे", "ते", "त्याचे", "त्यांचे",
		"त्याच्या", "त्यांच्या", "माझे", "आमचे", "खात्यावर", "खात्यात", "खाते", "खात्यामध्ये", "वर", "वरती", "मध्ये", "साठी",
		"चे", "चा", "ची", "चं", "च्या", "ला", "ना", "ने", "नी", "कडून", "कडे", "आज", "आत्ता", "आता", "जी", "भाऊ", "ताई",
		"काका", "काकू", "मावशी", "शेठ", "साहेब", "पैसे", "पैशे", "सामान", "सामानाचे", "माल", "किराणा", "बिल", "बिलाचे",
		"हिशोब", "नोंद", "नोंदवा", "एकूण", "फक्त", "बस", "म्हणून", "पाहिजे", "द्या", "घ्या")
)

func table(in ...map[string]float64) map[string]float64 {
	out := make(map[string]float64, len(in[0]))
	for _, m := range in {
		for w, n := range m {
			out[fold(w)] = n
		}
	}
	return out
}

// marathiNumbers are 1–100 in Marathi, as speech-to-text writes them, and
// the hundreds said as one word: "दोनशे" 200, "दीडशे" 150, "साडेतीनशे" 350.
func marathiNumbers() map[string]float64 {
	words := strings.Fields(`एक दोन तीन चार पाच सहा सात आठ नऊ दहा अकरा बारा तेरा चौदा पंधरा सोळा सतरा अठरा एकोणीस वीस
		एकवीस बावीस तेवीस चोवीस पंचवीस सव्वीस सत्तावीस अठ्ठावीस एकोणतीस तीस एकतीस बत्तीस तेहेतीस चौतीस पस्तीस छत्तीस
		सदतीस अडतीस एकोणचाळीस चाळीस एक्केचाळीस बेचाळीस त्रेचाळीस चव्वेचाळीस पंचेचाळीस सेहेचाळीस सत्तेचाळीस अठ्ठेचाळीस
		एकोणपन्नास पन्नास एक्कावन्न बावन्न त्रेपन्न चोपन्न पंचावन्न छप्पन्न सत्तावन्न अठ्ठावन्न एकोणसाठ साठ एकसष्ठ बासष्ठ
		त्रेसष्ठ चौसष्ठ पासष्ठ सहासष्ठ सदुसष्ठ अडुसष्ठ एकोणसत्तर सत्तर एकाहत्तर बाहत्तर त्र्याहत्तर चौऱ्याहत्तर पंच्याहत्तर
		शहात्तर सत्याहत्तर अठ्ठ्याहत्तर एकोणऐंशी ऐंशी एक्याऐंशी ब्याऐंशी त्र्याऐंशी चौऱ्याऐंशी पंच्याऐंशी शहाऐंशी सत्याऐंशी
		अठ्ठ्याऐंशी एकोणनव्वद नव्वद एक्याण्णव ब्याण्णव त्र्याण्णव चौऱ्याण्णव पंच्याण्णव शहाण्णव सत्त्याण्णव अठ्ठ्याण्णव
		नव्याण्णव शंभर`)
	out := make(map[string]float64, len(words)+60)
	for i, w := range words {
		out[w] = float64(i + 1)
	}
	// spellings speech-to-text also uses
	for w, n := range map[string]float64{"पंचाहत्तर": 75, "चौर्याहत्तर": 74, "चौर्याऐंशी": 84, "चौर्याण्णव": 94, "एकोणवीस": 19,
		"सत्त्याहत्तर": 77, "सत्याण्णव": 97, "शंभरच्या": 100, "पंच्चावन्न": 55} {
		out[w] = n
	}
	out["दीड"], out["अडीच"] = 1.5, 2.5
	for i, w := range words[:9] {
		n := float64(i + 1)
		out[w+"शे"] = n * 100
		out["साडे"+w+"शे"] = (n + 0.5) * 100
		out["सव्वा"+w+"शे"] = (n + 0.25) * 100
		out["पावणे"+w+"शे"] = (n - 0.25) * 100
	}
	out["दीडशे"], out["अडीचशे"] = 150, 250
	return out
}

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[fold(w)] = true
	}
	return m
}
