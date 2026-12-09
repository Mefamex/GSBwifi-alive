package portal

import "strings"

// trFold maps Turkish letters to ASCII lower case so that "GİRİŞ BAŞARILI",
// "Giriş başarılı" and "giris basarili" compare equal.
var trFold = strings.NewReplacer(
	"İ", "i", "I", "i", "ı", "i", "i̇", "i",
	"Ş", "s", "ş", "s", "Ğ", "g", "ğ", "g",
	"Ü", "u", "ü", "u", "Ö", "o", "ö", "o",
	"Ç", "c", "ç", "c",
)

// fold returns s in a case- and Turkish-diacritic-insensitive form.
func fold(s string) string {
	return strings.ToLower(trFold.Replace(s))
}

// containsFolded reports whether needle occurs in haystack, ignoring case and
// Turkish diacritics. An empty needle never matches.
func containsFolded(haystack, needle string) bool {
	needle = strings.TrimSpace(needle)
	if needle == "" {
		return false
	}
	return strings.Contains(fold(haystack), fold(needle))
}

// rejectionMarkers are folded page texts that confirm the portal rejected
// the credentials themselves.
var rejectionMarkers = []string{
	"kullanici adi veya sifre hatali",
	"kullanici adi ya da sifre hatali",
	"sifre hatali",
	"hatali sifre",
	"sifreniz hatali",
	"yanlis sifre",
	"bad credentials",
	"invalid credentials",
}

func containsRejection(body string) bool {
	for _, marker := range rejectionMarkers {
		if containsFolded(body, marker) {
			return true
		}
	}
	return false
}
