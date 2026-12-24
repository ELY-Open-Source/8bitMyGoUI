package pixel

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// IsNil tells nil funcs and pointers; nil slices are lists.
func IsNil(v any) bool {
	r := reflect.ValueOf(v)
	return (r.Kind() == reflect.Func || r.Kind() == reflect.Pointer) && r.IsNil()
}

// Flag is a state option as memo; nil is zero.
func Flag[T comparable](on func() T) *ui.Memo[T] {
	return ui.NewMemo(func() (v T) {
		if on != nil {
			v = on()
		}
		return v
	})
}

// Fixed gives a fixed choice to an option that follows.
func Fixed[T any](v T) func() T { return func() T { return v } }

// Str reads any string: Peek in Draw, Get in bindings.
func Str[V ui.StringValue](v V) *ui.Memo[string] {
	if IsNil(v) {
		panic("pixel: Str requires non-nil value")
	}
	switch x := any(v).(type) {
	case func() string:
		return ui.NewMemo(x)
	case *ui.Signal[string]:
		return ui.NewMemo(x.Get)
	case *ui.Memo[string]:
		return x
	case *ui.Async[string]:
		return ui.NewMemo(x.Get)
	}
	s := reflect.ValueOf(v).String()
	return ui.NewMemo(func() string { return s })
}

// Num reads any number value, as Str reads strings.
func Num[V ui.FloatValue](v V) *ui.Memo[float64] {
	if IsNil(v) {
		panic("pixel: Num requires non-nil value")
	}
	switch x := any(v).(type) {
	case func() float64:
		return ui.NewMemo(x)
	case *ui.Signal[float64]:
		return ui.NewMemo(x.Get)
	case *ui.Memo[float64]:
		return x
	case *ui.Async[float64]:
		return ui.NewMemo(x.Get)
	}
	n := reflect.ValueOf(v).Convert(reflect.TypeFor[float64]()).Float()
	return ui.NewMemo(func() float64 { return n })
}

// Bool reads any bool value, as Str reads strings.
func Bool[V ui.BoolValue](v V) *ui.Memo[bool] {
	if IsNil(v) {
		panic("pixel: Bool requires non-nil value")
	}
	switch x := any(v).(type) {
	case func() bool:
		return ui.NewMemo(x)
	case *ui.Signal[bool]:
		return ui.NewMemo(x.Get)
	case *ui.Memo[bool]:
		return x
	case *ui.Async[bool]:
		return ui.NewMemo(x.Get)
	}
	b := reflect.ValueOf(v).Bool()
	return ui.NewMemo(func() bool { return b })
}
