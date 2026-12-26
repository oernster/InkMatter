// Package testkit holds what the atlas's tests share: what is built in, read
// once, with a store kept in memory. Only test files may import it; the
// structural guard refuses it anywhere else.
package testkit

import (
	"sync"

	"inkmatter/internal/application"
	"inkmatter/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	d, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return d.Sources()
})

// Sources are the elements, nuclides and words built in.
func Sources() application.Sources { return loaded() }

// Kept is a store in memory; it fails with Err when that is set.
type Kept struct {
	State application.State
	Err   error
}

func (k *Kept) Read() (application.State, error) { return k.State, k.Err }

func (k *Kept) Write(s application.State) error {
	if k.Err == nil {
		k.State = s
	}
	return k.Err
}
