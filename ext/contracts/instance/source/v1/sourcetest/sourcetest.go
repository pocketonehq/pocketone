// Package sourcetest is an instance.source/v1 provider for tests: a fixed list of instances that a test can change
// while it runs, the way an edit to a host's instances file or a control plane's update would.
//
//	src, scope := sourcetest.Scope(instancetypesv1.Instance{ID: "a", Hosts: []string{"a.test"}})
//	m := pocker.NewManager(scope, pocker.ManagerOptions{...}) // reads instance.source/v1 from scope
//	src.Set(instancetypesv1.Instance{ID: "a", Hosts: []string{"a.test"}, Dev: true}) // an upsert, seen by Watch
package sourcetest

import (
	"context"
	"pocketone.dev/ext/contracts/types/instance/v1"
	"sync"

	"pocketone.dev/ext/contracts/instance/source/v1"
	"pocketone.dev/ext/extkit"
)

// Source is a sourcev1.Source whose instances a test sets. Changes made with Set and Delete reach every Watch.
type Source struct {
	mu       sync.Mutex
	list     []instancetypesv1.Instance
	watchers []chan instancetypesv1.Change
}

var _ sourcev1.Source = (*Source)(nil)

// New returns a source holding list.
func New(list ...instancetypesv1.Instance) *Source {
	return &Source{list: append([]instancetypesv1.Instance(nil), list...)}
}

// Scope returns a source holding list and a sealed host scope ("multisite") that provides it as instance.source/v1.
func Scope(list ...instancetypesv1.Instance) (*Source, *extkit.Scope) {
	src := New(list...)
	s := extkit.NewScope("multisite")
	prev := s.Registering("sourcetest")
	sourcev1.Contract.ProvideIn(s, src)
	s.Registering(prev)
	if err := s.Seal(nil); err != nil {
		panic(err)
	}
	return src, s
}

// ScopeOf is [Scope] for a test that never changes the list.
func ScopeOf(list ...instancetypesv1.Instance) *extkit.Scope {
	_, s := Scope(list...)
	return s
}

// Snapshot implements sourcev1.Source.
func (s *Source) Snapshot(context.Context) ([]instancetypesv1.Instance, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]instancetypesv1.Instance(nil), s.list...), nil
}

// Watch implements sourcev1.Source: the changes made after it, until ctx is done.
func (s *Source) Watch(ctx context.Context) (<-chan instancetypesv1.Change, error) {
	ch := make(chan instancetypesv1.Change, 64)
	s.mu.Lock()
	s.watchers = append(s.watchers, ch)
	s.mu.Unlock()
	go func() {
		defer extkit.Recover(nil, "sourcetest: Source.Watch")
		<-ctx.Done()
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, w := range s.watchers {
			if w == ch {
				s.watchers = append(s.watchers[:i], s.watchers[i+1:]...)
				break
			}
		}
		close(ch)
	}()
	return ch, nil
}

// Set adds inst, or replaces the instance with its ID, and tells every watcher.
func (s *Source) Set(inst instancetypesv1.Instance) {
	s.mu.Lock()
	defer s.mu.Unlock()
	replaced := false
	for i := range s.list {
		if s.list[i].ID == inst.ID {
			s.list[i], replaced = inst, true
		}
	}
	if !replaced {
		s.list = append(s.list, inst)
	}
	s.send(instancetypesv1.Change{Kind: instancetypesv1.Upsert, Instance: inst})
}

// Delete removes the instance with id and tells every watcher.
func (s *Source) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.list {
		if s.list[i].ID == id {
			s.list = append(s.list[:i], s.list[i+1:]...)
			break
		}
	}
	s.send(instancetypesv1.Change{Kind: instancetypesv1.Delete, Instance: instancetypesv1.Instance{ID: id}})
}

func (s *Source) send(c instancetypesv1.Change) {
	for _, w := range s.watchers {
		w <- c
	}
}
