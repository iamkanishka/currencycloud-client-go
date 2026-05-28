// Package http provides the HTTP transport adapter for the Currencycloud API.
package http

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

// StructToValues encodes a struct into url.Values using `form:"field_name"` tags.
// Fields tagged with `omitempty` are skipped when zero-valued.
func StructToValues(v interface{}) url.Values {
	out := url.Values{}
	if v == nil {
		return out
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return out
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return out
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		value := rv.Field(i)
		tag := field.Tag.Get("form")
		if tag == "" || tag == "-" {
			continue
		}
		parts := strings.SplitN(tag, ",", 2)
		name := parts[0]
		omitempty := len(parts) > 1 && parts[1] == "omitempty"
		if omitempty && isZero(value) {
			continue
		}
		out.Set(name, valueToString(value))
	}
	return out
}

// Params builds a url.Values map from alternating key/value string pairs,
// skipping any pair where the value is empty.
func Params(kv ...string) url.Values {
	if len(kv)%2 != 0 {
		panic("http.Params: odd number of arguments")
	}
	v := make(url.Values, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		if kv[i+1] != "" {
			v.Set(kv[i], kv[i+1])
		}
	}
	return v
}

// FromMap builds url.Values from a string map, skipping empty values.
func FromMap(m map[string]string) url.Values {
	v := make(url.Values, len(m))
	for k, val := range m {
		if val != "" {
			v.Set(k, val)
		}
	}
	return v
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Slice, reflect.Map:
		return v.Len() == 0
	default:
		return false
	}
}

func valueToString(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fmt.Sprintf("%d", v.Uint())
	case reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%g", v.Float())
	case reflect.Ptr:
		if v.IsNil() {
			return ""
		}
		return valueToString(v.Elem())
	default:
		return fmt.Sprintf("%v", v.Interface())
	}
}
