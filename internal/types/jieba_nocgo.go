//go:build !cgo

package types

import (
	"strings"
	"unicode"
)

type simpleJiebaSegmenter struct{}

func newJiebaSegmenter() JiebaSegmenter {
	return simpleJiebaSegmenter{}
}

func (simpleJiebaSegmenter) Cut(s string, hmm bool) []string {
	return simpleSegment(s)
}

func (simpleJiebaSegmenter) CutForSearch(s string, hmm bool) []string {
	return simpleSegment(s)
}

func simpleSegment(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
	if len(fields) == 0 {
		return nil
	}

	words := make([]string, 0, len(fields))
	for _, field := range fields {
		if field == "" {
			continue
		}
		if isAllHan(field) {
			runes := []rune(field)
			for i := range runes {
				if i+2 <= len(runes) {
					words = append(words, string(runes[i:i+2]))
				}
			}
			if len(runes) <= 2 {
				words = append(words, field)
			}
			continue
		}
		words = append(words, field)
	}
	return words
}

func isAllHan(s string) bool {
	for _, r := range s {
		if !unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return s != ""
}
