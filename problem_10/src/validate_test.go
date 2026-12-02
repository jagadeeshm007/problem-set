package validate

import (
	"errors"
	"slices"
	"testing"
)

type Address struct {
	City string `validate:"required"`
	Zip  string `validate:"min=5,max=5"`
}

type User struct {
	Name    string   `validate:"required,min=2,max=20"`
	Email   string   `validate:"required,email"`
	Age     int      `validate:"min=18,max=130"`
	Role    string   `validate:"oneof=admin|user|guest"`
	Tags    []string `validate:"max=3"`
	Address Address
	Backup  *Address
	Note    string // no tag: never validated
	secret  string `validate:"required"` // unexported: skipped
}

func validUser() User {
	return User{
		Name: "Ada", Email: "ada@example.com", Age: 36, Role: "admin",
		Tags: []string{"x"}, Address: Address{City: "London", Zip: "12345"},
	}
}

func asErrors(t *testing.T, err error) Errors {
	t.Helper()
	var errs Errors
	if !errors.As(err, &errs) {
		t.Fatalf("err = %v (%T), want validate.Errors", err, err)
	}
	return errs
}

func TestValidStruct(t *testing.T) {
	u := validUser()
	if err := Struct(u); err != nil {
		t.Errorf("Struct(valid value) = %v", err)
	}
	if err := Struct(&u); err != nil {
		t.Errorf("Struct(valid pointer) = %v", err)
	}
}

func TestEveryRuleFails(t *testing.T) {
	u := User{
		Name:    "J",
		Email:   "not-an-email",
		Age:     10,
		Role:    "root",
		Tags:    []string{"a", "b", "c", "d"},
		Address: Address{City: "", Zip: "12345"},
		Backup:  &Address{City: "Paris", Zip: "123"},
	}
	got := asErrors(t, Struct(&u))
	want := Errors{
		{"Name", "min"},
		{"Email", "email"},
		{"Age", "min"},
		{"Role", "oneof"},
		{"Tags", "max"},
		{"Address.City", "required"},
		{"Backup.Zip", "min"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n %v\nwant\n %v", got, want)
	}
}

func TestRequiredAndOptional(t *testing.T) {
	u := validUser()
	u.Name, u.Email = "", ""
	u.Age, u.Role, u.Tags = 0, "", nil // zero + not required: other rules are skipped
	u.Address.Zip = ""
	got := asErrors(t, Struct(u))
	want := Errors{{"Name", "required"}, {"Email", "required"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v (only the first failing rule per field is reported)", got, want)
	}
}

func TestStringLengthCountsRunes(t *testing.T) {
	type S struct {
		V string `validate:"max=3"`
	}
	if err := Struct(S{V: "héé"}); err != nil {
		t.Errorf("3 runes (5 bytes) should pass max=3, got %v", err)
	}
}

func TestEmailRule(t *testing.T) {
	type S struct {
		E string `validate:"email"`
	}
	for email, valid := range map[string]bool{
		"a@b.co": true, "first.last@sub.example.org": true,
		"plain": false, "@example.com": false, "a@b": false, "a@@b.com": false, "a@.com": false,
	} {
		err := Struct(S{E: email})
		if valid && err != nil {
			t.Errorf("%q should be valid, got %v", email, err)
		}
		if !valid && err == nil {
			t.Errorf("%q should be invalid", email)
		}
	}
}

func TestNumericKinds(t *testing.T) {
	type S struct {
		I8  int8           `validate:"max=10"`
		U   uint           `validate:"min=5"`
		F   float64        `validate:"min=0.5,max=1.5"`
		Arr [2]int         `validate:"max=2"`
		M   map[string]int `validate:"max=1"`
	}
	ok := S{I8: 10, U: 5, F: 1.5, M: map[string]int{"a": 1}}
	if err := Struct(ok); err != nil {
		t.Errorf("boundaries are inclusive, got %v", err)
	}
	bad := S{I8: 11, U: 4, F: 1.6, M: map[string]int{"a": 1, "b": 2}}
	got := asErrors(t, Struct(bad))
	want := Errors{{"I8", "max"}, {"U", "min"}, {"F", "max"}, {"M", "max"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSliceOfStructs(t *testing.T) {
	type Item struct {
		SKU string `validate:"required"`
	}
	type Order struct {
		Items []Item  `validate:"min=1"`
		Ptrs  []*Item // nil elements are skipped
	}
	got := asErrors(t, Struct(Order{
		Items: []Item{{"a"}, {""}, {"c"}, {""}},
		Ptrs:  []*Item{nil, {""}},
	}))
	want := Errors{{"Items[1].SKU", "required"}, {"Items[3].SKU", "required"}, {"Ptrs[1].SKU", "required"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBadTags(t *testing.T) {
	tests := map[string]any{
		"unknown rule": struct {
			X string `validate:"bogus"`
		}{"x"},
		"non-numeric min": struct {
			X int `validate:"min=abc"`
		}{1},
		"min on bool": struct {
			X bool `validate:"min=1"`
		}{true},
		"oneof no options": struct {
			X string `validate:"oneof="`
		}{"x"},
		"email on int": struct {
			X int `validate:"email"`
		}{1},
	}
	for name, v := range tests {
		t.Run(name, func(t *testing.T) {
			if err := Struct(v); !errors.Is(err, ErrBadTag) {
				t.Errorf("err = %v, want ErrBadTag", err)
			}
		})
	}
}

func TestNotStruct(t *testing.T) {
	var nilUser *User
	for name, v := range map[string]any{"int": 42, "nil": nil, "nil pointer": nilUser, "slice": []User{}} {
		if err := Struct(v); !errors.Is(err, ErrNotStruct) {
			t.Errorf("%s: err = %v, want ErrNotStruct", name, err)
		}
	}
}

func TestErrorStrings(t *testing.T) {
	e := FieldError{Field: "Address.City", Rule: "required"}
	if got := e.Error(); got != "Address.City: failed required" {
		t.Errorf("FieldError.Error() = %q", got)
	}
	errs := Errors{e, {Field: "Age", Rule: "min"}}
	if got := errs.Error(); got != "Address.City: failed required; Age: failed min" {
		t.Errorf("Errors.Error() = %q", got)
	}
}

func BenchmarkStruct(b *testing.B) {
	u := validUser()
	for b.Loop() {
		_ = Struct(&u)
	}
}
