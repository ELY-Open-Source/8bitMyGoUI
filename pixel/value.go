package pixel

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// isNil tells nil funcs and pointers; nil slices are lists.
func isNil(v any) bool {
	r := reflect.ValueOf(v)
	return (r.Kind() == reflect.Func || r.Kind() == reflect.Pointer) && r.IsNil()
}

// Flag is a state option as memo; nil is false.
func Flag(on func() bool) *ui.Memo[bool] {
	return ui.NewMemo(func() bool { return on != nil && on() })
}

// Str reads any string: Peek in Draw, Get in bindings.
func Str[V ui.StringValue](v V) *ui.Memo[string] {
	if isNil(v) {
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
	if isNil(v) {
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
