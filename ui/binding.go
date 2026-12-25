package ui

// Value constraints accepted by reactive properties, following MyGo 1.0 beta's
// ergonomics: a plain value, a function, a signal or a memo.

type StringValue interface {
	string | func() string | *Signal[string] | *Memo[string]
}

type BoolValue interface {
	bool | func() bool | Condition | *Signal[bool] | *Memo[bool]
}

type NumberValue interface {
	int | float64 | func() float64 | func() int | *Signal[float64] | *Signal[int] | *Memo[float64] | *Memo[int]
}

type ColorValue interface {
	Color | ThemeColor | func() Color | *Signal[Color] | *Memo[Color]
}

func bindAny[T comparable](v any, set func(T)) {
	switch x := v.(type) {
	case func() T:
		Bind(x, set)
	case *Signal[T]:
		Bind(x.Get, set)
	case *Memo[T]:
		Bind(x.Get, set)
	case T:
		set(x)
	}
}

func bindString[V StringValue](v V, set func(string)) {
	bindAny[string](any(v), set)
}

func bindBool[V BoolValue](v V, set func(bool)) {
	bindAny[bool](any(v), set)
}

func bindColor[V ColorValue](v V, set func(Color)) {
	if _, ok := any(v).(ThemeColor); ok {
		// Theme tokens are resolved by theme-aware style attributes instead of
		// being frozen into a concrete Color here.
		return
	}
	bindAny[Color](any(v), set)
}

func bindNumber[V NumberValue](v V, set func(float64)) {
	switch x := any(v).(type) {
	case int:
		set(float64(x))
	case float64:
		set(x)
	case func() float64:
		Bind(x, set)
	case func() int:
		Bind(func() float64 { return float64(x()) }, set)
	case *Signal[float64]:
		Bind(x.Get, set)
	case *Signal[int]:
		Bind(func() float64 { return float64(x.Get()) }, set)
	case *Memo[float64]:
		Bind(x.Get, set)
	case *Memo[int]:
		Bind(func() float64 { return float64(x.Get()) }, set)
	}
}
