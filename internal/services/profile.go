package services

import (
	"regexp"
	"strings"
	"unicode"
)

var words = regexp.MustCompile(`[\p{L}]+`)
var lookalikes = map[rune]rune{'A': 'А', 'B': 'В', 'C': 'С', 'E': 'Е', 'H': 'Н', 'K': 'К', 'M': 'М', 'O': 'О', 'P': 'Р', 'T': 'Т', 'X': 'Х', 'a': 'а', 'c': 'с', 'e': 'е', 'o': 'о', 'p': 'р', 'x': 'х', 'y': 'у'}

type Profile map[string]bool

func Learn(texts []string) Profile {
	profile := Profile{}
	for _, text := range texts {
		for _, word := range words.FindAllString(text, -1) {
			if strings.IndexFunc(word, func(r rune) bool { return !unicode.In(r, unicode.Cyrillic) }) < 0 {
				profile[strings.ToLower(word)] = true
			}
		}
	}
	return profile
}
func (p Profile) Clean(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.Map(func(r rune) rune {
		switch r {
		case '\u00ad':
			return -1
		case '\u00a0':
			return ' '
		case '\r':
			return '\n'
		}
		return r
	}, text)
	return words.ReplaceAllStringFunc(text, func(word string) string {
		if strings.IndexFunc(word, func(r rune) bool { return unicode.In(r, unicode.Cyrillic) }) < 0 {
			return word
		}
		candidate := strings.Map(func(r rune) rune {
			if c, ok := lookalikes[r]; ok {
				return c
			}
			return r
		}, word)
		if p[strings.ToLower(candidate)] {
			return candidate
		}
		return word
	})
}
