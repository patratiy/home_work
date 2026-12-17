package hw09structvalidator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	ErrLength = errors.New("wrong string length")
	ErrRegexp = errors.New("string does not match pattern")
	ErrIn     = errors.New("value is outside the allowed set")
	ErrMin    = errors.New("value is below the minimum")
	ErrMax    = errors.New("value exceeds the maximum")
)

type ValidationError struct {
	Field string
	Err   error
}

type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	messages := make([]string, len(v))
	for i, failure := range v {
		messages[i] = fmt.Sprintf("%s: %v", failure.Field, failure.Err)
	}
	return strings.Join(messages, "; ")
}

func Validate(v interface{}) error {
	value := reflect.ValueOf(v)
	if value.Kind() != reflect.Struct {
		return fmt.Errorf("expected a struct, got %T", v)
	}
	var failures ValidationErrors
	if err := failures.validateStruct(value, ""); err != nil {
		return err
	}
	if len(failures) > 0 {
		return failures
	}
	return nil
}

func (v *ValidationErrors) validateStruct(value reflect.Value, prefix string) error {
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		tag, ok := field.Tag.Lookup("validate")
		if !ok {
			continue
		}
		path := prefix + field.Name
		elem := value.Field(i)
		// A nested tag also allows traversal through an unexported struct container.
		if tag == "nested" && elem.Kind() == reflect.Struct {
			if err := v.validateStruct(elem, path+"."); err != nil {
				return err
			}
			continue
		}
		if field.IsExported() {
			if err := v.validateField(elem, path, tag); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
	}
	return nil
}

type rule struct {
	matches func(reflect.Value) bool
	failure error
}

func (v *ValidationErrors) validateField(value reflect.Value, field, tag string) error {
	typ := value.Type()
	isSlice := typ.Kind() == reflect.Slice
	if isSlice {
		typ = typ.Elem()
	}
	for _, spec := range strings.Split(tag, "|") {
		r, err := parseRule(typ.Kind(), spec)
		if err != nil {
			return fmt.Errorf("rule %q: %w", spec, err)
		}
		if isSlice {
			for i := 0; i < value.Len(); i++ {
				if !r.matches(value.Index(i)) {
					*v = append(*v, ValidationError{field, fmt.Errorf("element %d (%s): %w", i, spec, r.failure)})
				}
			}
		} else if !r.matches(value) {
			*v = append(*v, ValidationError{field, fmt.Errorf("%s: %w", spec, r.failure)})
		}
	}
	return nil
}

func parseRule(kind reflect.Kind, spec string) (rule, error) {
	name, arg, ok := strings.Cut(spec, ":")
	if !ok {
		return rule{}, errors.New("expected name:argument")
	}
	switch {
	case kind == reflect.String:
		return stringRule(name, arg)
	case kind == reflect.Int:
		return intRule(name, arg)
	default:
		return rule{}, fmt.Errorf("unsupported field type %s", kind)
	}
}

func stringRule(name, arg string) (rule, error) {
	switch name {
	case "len":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 {
			return rule{}, fmt.Errorf("invalid length %q", arg)
		}
		return rule{func(v reflect.Value) bool { return utf8.RuneCountInString(v.String()) == n }, ErrLength}, nil
	case "regexp":
		re, err := regexp.Compile("^(?:" + arg + ")$")
		if err != nil {
			return rule{}, err
		}
		return rule{func(v reflect.Value) bool { return re.MatchString(v.String()) }, ErrRegexp}, nil
	case "in":
		values := strings.Split(arg, ",")
		return rule{func(v reflect.Value) bool { return slices.Contains(values, v.String()) }, ErrIn}, nil
	}
	return rule{}, fmt.Errorf("unsupported string rule %q", name)
}

func intRule(name, arg string) (rule, error) {
	switch name {
	case "min", "max":
		n, err := strconv.Atoi(arg)
		if err != nil {
			return rule{}, err
		}
		if name == "min" {
			return rule{func(v reflect.Value) bool { return v.Int() >= int64(n) }, ErrMin}, nil
		}
		return rule{func(v reflect.Value) bool { return v.Int() <= int64(n) }, ErrMax}, nil
	case "in":
		items := strings.Split(arg, ",")
		values := make([]int64, len(items))
		for i, item := range items {
			n, err := strconv.Atoi(item)
			if err != nil {
				return rule{}, err
			}
			values[i] = int64(n)
		}
		return rule{func(v reflect.Value) bool { return slices.Contains(values, v.Int()) }, ErrIn}, nil
	}
	return rule{}, fmt.Errorf("unsupported int rule %q", name)
}
