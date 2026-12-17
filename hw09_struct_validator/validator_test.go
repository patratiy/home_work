package hw09structvalidator

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type UserRole string

// Test the function on different structures and other types.
type (
	User struct {
		ID     string `json:"id" validate:"len:36"`
		Name   string
		Age    int      `validate:"min:18|max:50"`
		Email  string   `validate:"regexp:^\\w+@\\w+\\.\\w+$"`
		Role   UserRole `validate:"in:admin,stuff"`
		Phones []string `validate:"len:11"`
		meta   json.RawMessage
	}

	App struct {
		Version string `validate:"len:5"`
	}

	Token struct {
		Header    []byte
		Payload   []byte
		Signature []byte
	}

	Response struct {
		Code int    `validate:"in:200,404,500"`
		Body string `json:"omitempty"`
	}
)

func checkFailures(t *testing.T, input interface{}, want ...ValidationError) {
	t.Helper()
	err := Validate(input)
	if len(want) == 0 {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	var got ValidationErrors
	if !errors.As(err, &got) || len(got) != len(want) {
		t.Fatalf("got %v, want %v", err, want)
	}
	for i, w := range want {
		if got[i].Field != w.Field || !errors.Is(got[i].Err, w.Err) {
			t.Errorf("failure %d: got %v, want %v", i, got[i], w)
		}
	}
}

func TestValidate(t *testing.T) {
	t.Run("valid user", func(t *testing.T) {
		checkFailures(t, User{
			ID: strings.Repeat("a", 36), Age: 18, Email: "test@example.com",
			Role: "admin", Phones: []string{"12345678901"}, meta: json.RawMessage("null"),
		})
	})
	t.Run("all invalid user fields", func(t *testing.T) {
		checkFailures(t, User{Phones: []string{"", "12345678901", "short"}},
			ValidationError{"ID", ErrLength}, ValidationError{"Age", ErrMin},
			ValidationError{"Email", ErrRegexp}, ValidationError{"Role", ErrIn},
			ValidationError{"Phones", ErrLength}, ValidationError{"Phones", ErrLength})
	})
	t.Run("ignored fields", func(t *testing.T) {
		checkFailures(t, struct {
			hidden int `validate:"unknown"`
			Data   chan int
			Body   bool `json:"body"`
		}{hidden: 42})
		checkFailures(t, Token{})
		checkFailures(t, struct{}{})
	})
	t.Run("supplied examples", func(t *testing.T) {
		checkFailures(t, App{"1.2.3"})
		checkFailures(t, App{}, ValidationError{"Version", ErrLength})
		checkFailures(t, Response{Code: 404})
		checkFailures(t, Response{Code: 201}, ValidationError{"Code", ErrIn})
	})
}

// tagged builds a single-field struct so the same table can exercise different tags and field types.
func tagged(value interface{}, spec string) interface{} {
	typ := reflect.StructOf([]reflect.StructField{{
		Name: "Value", Type: reflect.TypeOf(value), Tag: reflect.StructTag("validate:" + strconv.Quote(spec)),
	}})
	result := reflect.New(typ).Elem()
	result.Field(0).Set(reflect.ValueOf(value))
	return result.Interface()
}

func TestRules(t *testing.T) {
	type score int
	tests := []struct {
		name  string
		value interface{}
		tag   string
		want  []error
	}{
		{"zero length", "", "len:0", nil},
		{"unexpected nonempty", " ", "len:0", []error{ErrLength}},
		{"unicode code points", "я🙂", "len:2", nil},
		{"combining mark", "e\u0301", "len:1", []error{ErrLength}},
		{"decimal digits", "001", `regexp:\d+`, nil},
		{"regexp rejects prefix", "a123", `regexp:\d+`, []error{ErrRegexp}},
		{"regexp rejects suffix", "123a", `regexp:\d+`, []error{ErrRegexp}},
		{"empty regexp", "", "regexp:", nil},
		{"colon in regexp", "a:b", "regexp:a:b", nil},
		{"empty string in set", "", "in:x,", nil},
		{"spaces in set", " b", "in:a, b", nil},
		{"exact membership", "fo", "in:foo,bar", []error{ErrIn}},
		{"case sensitive", "Foo", "in:foo,bar", []error{ErrIn}},
		{"several failed rules", "a", `regexp:\d+|len:2`, []error{ErrRegexp, ErrLength}},
		{"inclusive minimum", -2, "min:-2|max:0", nil},
		{"inclusive maximum", 0, "min:-2|max:0", nil},
		{"below minimum", -3, "min:-2|max:0", []error{ErrMin}},
		{"above maximum", 1, "min:-2|max:0", []error{ErrMax}},
		{"int lower limit", math.MinInt, "min:" + strconv.Itoa(math.MinInt), nil},
		{"int upper limit", math.MaxInt, "max:" + strconv.Itoa(math.MaxInt), nil},
		{"named integer", score(-1), "in:0,-1,2", nil},
		{"number outside set", 1, "in:-1,10", []error{ErrIn}},
		{"nil strings", []string(nil), "len:2", nil},
		{"empty integers", []int{}, "in:1,2", nil},
		{"named strings", []UserRole{"admin", "user"}, "in:admin,user", nil},
		{
			"all elements and rules",
			[]score{-1, 0, 5, 5},
			"min:0|max:2|in:0,1",
			[]error{ErrMin, ErrMax, ErrMax, ErrIn, ErrIn, ErrIn},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := make([]ValidationError, len(tc.want))
			for i, err := range tc.want {
				want[i] = ValidationError{"Value", err}
			}
			checkFailures(t, tagged(tc.value, tc.tag), want...)
		})
	}
}

func TestNested(t *testing.T) {
	type Meta struct {
		Code int `validate:"min:1"`
	}
	type Profile struct {
		Meta `validate:"nested"`
		Name string `validate:"len:1"`
	}
	type Account struct {
		profile Profile `validate:"nested"`
		Ignored Meta
		Other   Meta `validate:"nested"`
	}
	checkFailures(t, Account{}, ValidationError{"profile.Meta.Code", ErrMin},
		ValidationError{"profile.Name", ErrLength}, ValidationError{"Other.Code", ErrMin})
	checkFailures(t, Account{profile: Profile{Meta{1}, "ю"}, Other: Meta{2}})
}

func TestProgramErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input interface{}
	}{
		{"nil", nil},
		{"typed nil", (*App)(nil)},
		{"pointer", &App{}},
		{"number", 0},
		{"slice", []App{}},
		{"map", map[string]int{}},
		{"empty tag", tagged(1, "")},
		{"missing colon", tagged(1, "min")},
		{"unknown rule", tagged("", "unknown:x")},
		{"wrong string rule", tagged("", "max:1")},
		{"wrong int rule", tagged(1, "len:1")},
		{"unsupported bool", tagged(false, "in:true")},
		{"nested scalar", tagged(1, "nested")},
		{"unsupported slice", tagged([]bool(nil), "min:1")},
		{"empty threshold", tagged(0, "min:")},
		{"fractional threshold", tagged(1, "max:1.5")},
		{"overflow", tagged(1, "max:"+strconv.Itoa(math.MaxInt)+"0")},
		{"bad length", tagged("", "len:abc")},
		{"negative length", tagged("", "len:-1")},
		{"invalid regexp on empty slice", tagged([]string{}, "regexp:[")},
		{"bad list after match", tagged(1, "in:1,two")},
		{"empty number in list", tagged(1, "in:1,")},
		{"empty rule after failure", tagged(0, "min:1|")},
		{"nested configuration error", struct {
			Child struct {
				X int `validate:"in:x"`
			} `validate:"nested"`
		}{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(tc.input)
			var failures ValidationErrors
			if err == nil || errors.As(err, &failures) {
				t.Fatalf("expected a program error, got %v", err)
			}
		})
	}
}

func TestValidationErrorsMessage(t *testing.T) {
	if got := (ValidationErrors{}).Error(); got != "" {
		t.Errorf("empty errors rendered as %q", got)
	}
	err := Validate(tagged([]int{-1, 2, -3}, "min:0"))
	if err == nil {
		t.Fatal("expected errors for elements 0 and 2")
	}
	for _, part := range []string{"Value", "element 0", "element 2", "min:0", ErrMin.Error()} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("missing %q in %q", part, err)
		}
	}
}

func TestStringRuleCombination(t *testing.T) {
	type ticket struct {
		Code string `validate:"regexp:\\d+|len:3|in:007,123,abc,12"`
	}
	for _, tc := range []struct {
		name string
		code string
		want []ValidationError
	}{
		{"all rules pass", "007", nil},
		{"only regexp fails", "abc", []ValidationError{{"Code", ErrRegexp}}},
		{"only length fails", "12", []ValidationError{{"Code", ErrLength}}},
		{"only membership fails", "999", []ValidationError{{"Code", ErrIn}}},
		{"all rules fail", "", []ValidationError{{"Code", ErrRegexp}, {"Code", ErrLength}, {"Code", ErrIn}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkFailures(t, ticket{Code: tc.code}, tc.want...)
		})
	}
}

func TestNestedSliceRevalidation(t *testing.T) {
	type labels []string
	type group struct {
		Labels labels `validate:"in:red,blue"`
	}
	input := struct {
		First  group `validate:"nested"`
		Second group `validate:"nested"`
	}{
		First:  group{Labels: labels{"red", "green"}},
		Second: group{Labels: labels{"green", "blue"}},
	}
	checkFailures(t, input, ValidationError{"First.Labels", ErrIn}, ValidationError{"Second.Labels", ErrIn})
	input.First.Labels[1] = "blue"
	checkFailures(t, input, ValidationError{"Second.Labels", ErrIn})
	input.Second.Labels[0] = "red"
	checkFailures(t, input)
}

func TestProgramErrorAfterInvalidField(t *testing.T) {
	input := struct {
		Name string `validate:"len:1"`
		Meta struct {
			IDs []int `validate:"min:bad"`
		} `validate:"nested"`
	}{}
	err := Validate(input)
	var failures ValidationErrors
	if err == nil || errors.As(err, &failures) {
		t.Fatalf("expected a configuration error after the Name failure, got %v", err)
	}
	if !strings.Contains(err.Error(), "Meta.IDs") || !strings.Contains(err.Error(), "min:bad") {
		t.Errorf("missing nested field or invalid rule in %q", err)
	}
}

func TestEmbeddedFieldWithShadowedName(t *testing.T) {
	type Defaults struct {
		Limit int `validate:"min:1"`
	}
	type settings struct {
		Defaults `validate:"nested"`
		Limit    int `validate:"max:10"`
	}
	checkFailures(t, settings{Limit: 11}, ValidationError{"Defaults.Limit", ErrMin}, ValidationError{"Limit", ErrMax})
	checkFailures(t, settings{Defaults: Defaults{Limit: 1}, Limit: 10})
}
