// Package person validates human names the same way Keycloak's person-name-prohibited-characters
// validator does, so a name accepted here is never rejected by the Keycloak user profile.
package person

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	NameMin = 2
	NameMax = 100
)

// Characters Keycloak rejects in firstName/lastName.
const prohibited = `<>&"$%!#?§;*~/\|^=[]{}()`

// CleanName trims and collapses whitespace. ok=false when empty after trimming, outside 2-100 characters,
// or containing control or prohibited characters.
func CleanName(input string) (string, bool) {
	name := strings.Join(strings.Fields(input), " ")
	n := utf8.RuneCountInString(name)
	if n < NameMin || n > NameMax {
		return "", false
	}
	for _, r := range name {
		if unicode.IsControl(r) || strings.ContainsRune(prohibited, r) {
			return "", false
		}
	}
	return name, true
}
