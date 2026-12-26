// Package words is what the atlas says in words of others, by the name of what each
// passage is about (FR-011).
package words

import "remarkablepro-common/domain/passage"

// Book is every passage by the name of what it is about: the elements' by their
// symbols, the nuclides' by their names.
type Book struct {
	Elements, Nuclides map[string]passage.Passage
}
