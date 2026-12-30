// Package inflector implements common strings transformation utils.
package inflector

import (
	"regexp"
	"strings"
	"unicode"
)

var columnifyRemoveRegex = regexp.MustCompile(`[^\w\.\*\-\_\@\#]+`)
var snakecaseSplitRegex = regexp.MustCompile(`[\W_]+`)

// UcFirst converts the first character of a string into uppercase.
func UcFirst(str string) string {
	if str == "" {
		return ""
	}

	s := []rune(str)

	return string(unicode.ToUpper(s[0])) + string(s[1:])
}

// Columnify strips invalid db identifier characters.
func Columnify(str string) string {
	return columnifyRemoveRegex.ReplaceAllString(str, "")
}

// Sentenize converts and normalizes string into a sentence.
func Sentenize(str string) string {
	str = strings.TrimSpace(str)
	if str == "" {
		return ""
	}

	str = UcFirst(str)

	lastChar := str[len(str)-1:]
	if lastChar != "." && lastChar != "?" && lastChar != "!" {
		return str + "."
	}

	return str
}

// Sanitize sanitizes `str` by removing all characters satisfying `removePattern`.
// Returns an error if the pattern is not valid regex string.
func Sanitize(str string, removePattern string) (string, error) {
	exp, err := regexp.Compile(removePattern)
	if err != nil {
		return "", err
	}

	return exp.ReplaceAllString(str, ""), nil
}

// Snakecase removes all non word characters and converts any english text into a snakecase.
// "ABBREVIATIONS" are preserved, eg. "myTestDB" will become "my_test_db".
func Snakecase(str string) string {
	var result strings.Builder

	// split at any non word character and underscore
	words := snakecaseSplitRegex.Split(str, -1)

	for _, word := range words {
		if word == "" {
			continue
		}

		if result.Len() > 0 {
			result.WriteString("_")
		}

		for i, c := range word {
			if unicode.IsUpper(c) && i > 0 &&
				// is not a following uppercase character
				!unicode.IsUpper(rune(word[i-1])) {
				result.WriteString("_")
			}

			result.WriteRune(c)
		}
	}

	return strings.ToLower(result.String())
}

// Camelize converts the provided string to its "CamelCased" version
// (non alphanumeric characters are removed).
//
// For example:
//
//	inflector.Camelize("send_email") // "SendEmail"
func Camelize(str string) string {
	var result strings.Builder

	var isPrevSpecial bool

	for _, c := range str {
		if !unicode.IsLetter(c) && !unicode.IsNumber(c) {
			isPrevSpecial = true
			continue
		}

		if isPrevSpecial || result.Len() == 0 {
			isPrevSpecial = false
			result.WriteRune(unicode.ToUpper(c))
		} else {
			result.WriteRune(c)
		}
	}

	return result.String()
}

// Old-new replacement characters mapping used by the Slugify helper.
//
// Please note that it is manually complied from various internet
// resources and it is incomplete. More characters can be added on
// users demand as long as there is no ambiguity in the "translation".
var slugifyReplacer = strings.NewReplacer(
	// german
	"ä", "ae",
	"ö", "oe",
	"ü", "ue",
	"ß", "ss",

	// cyrillic
	"а", "a",
	"б", "b",
	"в", "v",
	"г", "g",
	"д", "d",
	"е", "e",
	"ж", "zh",
	"з", "z",
	"и", "i",
	"й", "i",
	"к", "k",
	"л", "l",
	"м", "m",
	"н", "n",
	"о", "o",
	"п", "p",
	"р", "r",
	"с", "s",
	"т", "t",
	"у", "u",
	"ф", "f",
	"х", "h",
	"ц", "c",
	"ч", "ch",
	"ш", "sh",
	"щ", "sht",
	"ъ", "y",
	"ь", "x",
	"ю", "u",
	"я", "q",
	"ђ", "dj",
	"ё", "yo",
	"є", "ye",
	"і", "i",
	"ґ", "g",
	"ї", "i",
	"ј", "j",
	"ћ", "c",
	"ы", "y",
	"э", "e",

	// spanish/french
	"á", "a",
	"à", "a",
	"â", "a",
	"é", "e",
	"è", "e",
	"ë", "e",
	"ê", "e",
	"æ", "ae",
	"ç", "c",
	"î", "i",
	"í", "i",
	"ï", "i",
	"ô", "o",
	"ó", "o",
	"œ", "oe",
	"ù", "u",
	"ú", "u",
	"û", "u",
	"ÿ", "y",
	"ñ", "n",

	// greek
	"α", "a",
	"ά", "a",
	"β", "v",
	"γ", "g",
	"δ", "d",
	"ε", "e",
	"έ", "e",
	"ζ", "z",
	"η", "i",
	"θ", "th",
	"ι", "i",
	"ί", "i",
	"κ", "k",
	"λ", "l",
	"μ", "m",
	"ν", "n",
	"ξ", "x",
	"ο", "o",
	"ό", "o",
	"π", "p",
	"ρ", "r",
	"σ", "s",
	"ς", "s",
	"τ", "t",
	"υ", "u",
	"ύ", "u",
	"φ", "f",
	"χ", "ch",
	"ψ", "ps",
	"ω", "o",
)

// Slugify returns a "slugified" version of the provided plain string, meaning:
//   - the output is lower-cased without punctuation
//   - known mapped characters are transliterated to their english equivalent
//   - spaces and other special characters are replaced with a single delimiter
//
// Returns an empty string if all characters are unknown.
//
// For example:
//
//	inflector.Slugify("Здравей, свят 123!", "-") // "zdravei-svqt-123"
//	inflector.Slugify("!@#", "-") // "" (empty string because the characters are unknown)
func Slugify(str, delimiter string) string {
	var result strings.Builder

	var isPrevSpecial, hasAtleastOneChar bool

	str = slugifyReplacer.Replace(strings.ToLower(str))

	for _, c := range str {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			if isPrevSpecial {
				isPrevSpecial = false
				result.WriteString(delimiter)
			}

			hasAtleastOneChar = true
			result.WriteRune(c)
		} else if !isPrevSpecial && hasAtleastOneChar {
			isPrevSpecial = true
		}
	}

	return result.String()
}
