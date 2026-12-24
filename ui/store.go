package ui

import "reflect"

// safeEqual compares values with == only when both dynamic types are comparable
// at runtime (so T = any or uncomparable struct fields never panic), without
// reflect.DeepEqual. Uncomparable values report false (treated as changed).
func safeEqual[T any](a, b T) bool {
	va := reflect.ValueOf(a)
	if !va.IsValid() || !va.Comparable() {
		return false
	}
	vb := reflect.ValueOf(b)
	if !vb.IsValid() || !vb.Comparable() {
		return false
	}
	return any(a) == any(b)
}

// Store holds a mutable value T with reactive root reads. The zero value of
// Store is ready to use. Writes and Update run on the UI thread; consumers who
// only care about one field should derive a field Memo with Field.
type Store[T any] struct {
	value T
	dep   depNode
}

// NewStore creates a Store holding v.
func NewStore[T any](v T) *Store[T] { return &Store[T]{value: v} }

// Get returns the current store value, subscribing the running computation to
// whole-store changes.
func (s *Store[T]) Get() T {
	track(&s.dep)
	return s.value
}

// Peek returns the current store value without subscribing.
func (s *Store[T]) Peek() T { return s.value }

// Set replaces the whole value. For runtime-comparable values an equal value
// wakes nothing; otherwise root readers are notified.
func (s *Store[T]) Set(v T) {
	if safeEqual(s.value, v) {
		return
	}
	s.value = v
	s.dep.bump()
	flush()
}

// Update mutates the value in place via fn (which may edit individual fields on
// the *T pointer) and notifies root readers. Field memos created with Field
// diff their selected field value so unchanged field bindings stay asleep.
func (s *Store[T]) Update(fn func(*T)) {
	if fn == nil {
		return
	}
	fn(&s.value)
	s.dep.bump()
	flush()
}

// Field derives a field-level Memo from store using the read-only selector
// path. The memo tracks the store's root change signal, re-evaluates path and
// only wakes its own readers when the selected field value differs under eq
// (default safeEqual). Mutating unread fields in Store.Update therefore never
// wakes bindings of this field.
func Field[T any, E any](s *Store[T], path func(T) E, eq ...func(a, b E) bool) *Memo[E] {
	var equal func(a, b E) bool = safeEqual[E]
	if len(eq) > 0 && eq[0] != nil {
		equal = eq[0]
	}
	return NewMemoFunc(func() E {
		track(&s.dep)
		return path(s.value)
	}, equal)
}

// Reconcile aligns next with prev by key for immutable list updates. For each
// item in next with a matching unused key in prev (FIFO order for duplicate
// keys), the previous element is reused when equal is omitted, or when
// equal(prevItem, nextItem) is true; otherwise next's new element is used. New
// keys use next's element. Returns a fresh slice and never mutates prev or next.
// Reusing previous pointers lets Each keep rows (and row-local state) for
// unchanged items.
func Reconcile[T any, K comparable](prev, next []T, key func(T) K, equal ...func(a, b T) bool) []T {
	pools := make(map[K][]T, len(prev))
	for _, item := range prev {
		k := key(item)
		pools[k] = append(pools[k], item)
	}
	cursor := make(map[K]int, len(pools))
	out := make([]T, 0, len(next))
	var eq func(a, b T) bool
	if len(equal) > 0 {
		eq = equal[0]
	}
	for _, item := range next {
		k := key(item)
		i := cursor[k]
		pool := pools[k]
		if i < len(pool) {
			candidate := pool[i]
			cursor[k] = i + 1
			if eq == nil || eq(candidate, item) {
				out = append(out, candidate)
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

// ListValueFunc creates a slice Signal that skips notification when Set is
// given a slice equal element-by-element. When equal is omitted each element
// uses safeEqual (== for comparable element types). Works with Each for
// comparable T and provides non-comparable element comparison when eq is set.
func ListValueFunc[T any](v []T, equal ...func(a, b T) bool) *Signal[[]T] {
	var elemEq func(a, b T) bool = safeEqual[T]
	if len(equal) > 0 && equal[0] != nil {
		elemEq = equal[0]
	}
	return NewSignalFunc(v, func(a, b []T) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if !elemEq(a[i], b[i]) {
				return false
			}
		}
		return true
	})
}
