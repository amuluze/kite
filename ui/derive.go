package ui

import "slices"

// Watch runs apply whenever read() returns a value different (by ==) from the
// previous run's result. apply is not called on the first run. Effects and
// cleanups belong to the current owner.
func Watch[T comparable](read func() T, apply func(v, prev T)) *Effect {
	return WatchOn(false, read, apply)
}

// WatchOn is Watch with explicit initial-callback control: when init is true,
// the first run calls apply(v, zeroT) with the zero value of T as prev.
// Subsequent runs only call apply when v != prev (equality on read's result).
func WatchOn[T comparable](init bool, read func() T, apply func(v, prev T)) *Effect {
	var prev T
	first := true
	return NewEffect(func() {
		v := read()
		if first {
			first = false
			prev = v
			if init && apply != nil {
				var zero T
				untracked(func() { apply(v, zero) })
			}
			return
		}
		if v != prev {
			old := prev
			prev = v
			if apply != nil {
				untracked(func() { apply(v, old) })
			}
		}
	})
}

// Selector tracks a single comparable key from a tracked source function and
// offers key-level membership reads: Is(k) only wakes readers for whom the
// answer changes when the key moves.
type Selector[K comparable] struct {
	cur     K
	started bool
	stopped bool
	buckets map[K]*depNode
	eff     *Effect
}

// NewSelector creates a key selector driven by source. It is owned by the
// current reactive/view owner when one is active; Stop (also called on owner
// disposal) stops watching the source.
func NewSelector[K comparable](source func() K) *Selector[K] {
	s := &Selector[K]{buckets: make(map[K]*depNode)}
	s.eff = NewEffect(func() {
		next := source()
		prev := s.cur
		had := s.started
		s.cur = next
		s.started = true
		if had && prev != next {
			if b, ok := s.buckets[prev]; ok {
				b.bump()
			}
			if b, ok := s.buckets[next]; ok {
				b.bump()
			}
		}
	})
	if currentOwner != nil {
		OnCleanup(s.Stop)
	}
	return s
}

func (s *Selector[K]) bucket(k K) *depNode {
	if s.buckets == nil {
		s.buckets = make(map[K]*depNode)
	}
	b := s.buckets[k]
	if b == nil {
		b = &depNode{}
		s.buckets[k] = b
	}
	return b
}

// Is reports whether the current source key equals k, subscribing the running
// computation to k's bucket only. Moving the key from A to B wakes Is(A) and
// Is(B) readers, never an Is(C) reader.
func (s *Selector[K]) Is(k K) bool {
	if s.stopped {
		return s.cur == k
	}
	track(s.bucket(k))
	return s.cur == k
}

// Peek reports the match for k without subscribing.
func (s *Selector[K]) Peek(k K) bool { return s.cur == k }

// Stop detaches the selector from its source. Idempotent.
func (s *Selector[K]) Stop() {
	if s == nil || s.stopped {
		return
	}
	s.stopped = true
	if s.eff != nil {
		s.eff.Stop()
	}
	clear(s.buckets)
}

// Set is a fine-grained set of comparable keys. Has(k) readers are only woken
// when k's membership changes; Keys and Len readers are woken only when the
// key collection changes. The zero value is ready to use. Mutate only on the UI
// thread; read from bindings/effects.
type Set[K comparable] struct {
	items   map[K]struct{}
	order   []K
	buckets map[K]*depNode
	listDep depNode
}

// NewSet creates a Set containing keys (duplicates ignored, insertion order kept).
func NewSet[K comparable](keys ...K) *Set[K] {
	s := &Set[K]{}
	if len(keys) > 0 {
		s.Add(keys...)
	}
	return s
}

func (s *Set[K]) bucket(k K) *depNode {
	if s.buckets == nil {
		s.buckets = make(map[K]*depNode)
	}
	b := s.buckets[k]
	if b == nil {
		b = &depNode{}
		s.buckets[k] = b
	}
	return b
}

// Has reports membership of k and subscribes the running computation to k only.
func (s *Set[K]) Has(k K) bool {
	track(s.bucket(k))
	_, ok := s.items[k]
	return ok
}

// PeekHas reports membership of k without subscribing.
func (s *Set[K]) PeekHas(k K) bool {
	_, ok := s.items[k]
	return ok
}

func (s *Set[K]) notify(changed []K, listChanged bool) {
	if len(changed) == 0 && !listChanged {
		return
	}
	for _, k := range changed {
		if b, ok := s.buckets[k]; ok {
			b.bump()
		}
	}
	if listChanged {
		s.listDep.bump()
	}
	flush()
}

// Add inserts keys; already-present keys are no-ops and wake nothing.
func (s *Set[K]) Add(keys ...K) {
	var changed []K
	for _, k := range keys {
		if s.items == nil {
			s.items = make(map[K]struct{})
		}
		if _, ok := s.items[k]; ok {
			continue
		}
		s.items[k] = struct{}{}
		s.order = append(s.order, k)
		changed = append(changed, k)
	}
	s.notify(changed, len(changed) > 0)
}

// Delete removes keys; absent keys are no-ops and wake nothing.
func (s *Set[K]) Delete(keys ...K) {
	var removed []K
	for _, k := range keys {
		if _, ok := s.items[k]; !ok {
			continue
		}
		delete(s.items, k)
		removed = append(removed, k)
	}
	if len(removed) == 0 {
		return
	}
	del := make(map[K]struct{}, len(removed))
	for _, k := range removed {
		del[k] = struct{}{}
	}
	kept := s.order[:0]
	for _, k := range s.order {
		if _, drop := del[k]; !drop {
			kept = append(kept, k)
		}
	}
	s.order = kept
	s.notify(removed, true)
}

// Toggle flips membership of k.
func (s *Set[K]) Toggle(k K) {
	if _, ok := s.items[k]; ok {
		s.Delete(k)
		return
	}
	s.Add(k)
}

// Replace replaces the set contents with keys (deduplicated in first-seen
// order). Only Has readers of keys whose membership flipped and collection
// readers when the resulting ordered key list changed are woken.
func (s *Set[K]) Replace(keys ...K) {
	var nextOrder []K
	seen := make(map[K]struct{}, len(keys))
	for _, k := range keys {
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		nextOrder = append(nextOrder, k)
	}
	if s.items == nil {
		s.items = make(map[K]struct{})
	}
	nextItems := make(map[K]struct{}, len(nextOrder))
	for _, k := range nextOrder {
		nextItems[k] = struct{}{}
	}
	var changed []K
	for k := range s.items {
		if _, keep := nextItems[k]; !keep {
			changed = append(changed, k)
		}
	}
	for k := range nextItems {
		if _, had := s.items[k]; !had {
			changed = append(changed, k)
		}
	}
	orderChanged := !slices.Equal(s.order, nextOrder)
	if len(changed) == 0 && !orderChanged {
		return
	}
	s.items = nextItems
	s.order = nextOrder
	s.notify(changed, orderChanged || len(changed) > 0)
}

// Clear empties the set. Clearing an already-empty set wakes nothing.
func (s *Set[K]) Clear() {
	if len(s.items) == 0 {
		return
	}
	changed := append([]K(nil), s.order...)
	s.items = make(map[K]struct{})
	s.order = nil
	s.notify(changed, true)
}

// Keys returns a copy of the keys in insertion order, subscribing the running
// computation to key-set changes.
func (s *Set[K]) Keys() []K {
	track(&s.listDep)
	return append([]K{}, s.order...)
}

// Len returns the number of keys, subscribing the running computation to
// key-set changes.
func (s *Set[K]) Len() int {
	track(&s.listDep)
	return len(s.items)
}
