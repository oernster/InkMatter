// Package passage is what the atlas says in words of others: whole sentences of
// a Wikipedia article at a recorded revision, unchanged (FR-011).
package passage

import "strings"

// Passage is what is said about one thing and the article it is from.
type Passage struct {
	Article   string
	Revision  int64
	Sentences []string
}

// Text is the sentences one after another.
func (p Passage) Text() string { return strings.Join(p.Sentences, " ") }

// Book is every passage by the name of what it is about: the elements' by their
// symbols, the nuclides' by their names.
type Book struct {
	Elements, Nuclides map[string]Passage
}
