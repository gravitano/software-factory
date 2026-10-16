package httpx

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Optional is a nullable JSON field that remembers whether it was present, so
// an absent field can be told apart from an explicit null in PATCH-like
// bodies. Tag the field with `json:",omitempty" required:"false"`.
type Optional[T any] struct {
	Set   bool
	Null  bool
	Value T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Null = true
		return nil
	}
	return json.Unmarshal(data, &o.Value)
}

func (o Optional[T]) Schema(r huma.Registry) *huma.Schema {
	schema := huma.SchemaFromType(r, reflect.TypeFor[T]())
	schema.Nullable = true
	return schema
}

// Has reports whether the field carries a non-null value.
func (o Optional[T]) Has() bool { return o.Set && !o.Null }

// OptionalParam is a query parameter that remembers whether it was sent.
type OptionalParam[T any] struct {
	Value T
	IsSet bool
}

func (o OptionalParam[T]) Schema(r huma.Registry) *huma.Schema {
	return huma.SchemaFromType(r, reflect.TypeFor[T]())
}

func (o *OptionalParam[T]) Receiver() reflect.Value { return reflect.ValueOf(o).Elem().Field(0) }

func (o *OptionalParam[T]) OnParamSet(isSet bool, _ any) { o.IsSet = isSet }
