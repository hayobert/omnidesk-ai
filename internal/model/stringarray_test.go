package model

import (
	"reflect"
	"testing"
)

func TestStringArrayValueAndScan(t *testing.T) {
	want := StringArray{"http://localhost:3000", `https://example.com/path,with,comma`, `quote"and\\slash`}
	value, err := want.Value()
	if err != nil {
		t.Fatalf("Value() error = %v", err)
	}
	var got StringArray
	if err := got.Scan(value); err != nil {
		t.Fatalf("Scan() error = %v (value %q)", err, value)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip mismatch: got %#v, want %#v", got, want)
	}
}

func TestStringArrayEmptyAndNil(t *testing.T) {
	value, err := (StringArray{}).Value()
	if err != nil || value != "{}" {
		t.Fatalf("empty Value() = %v, %v; want {}, nil", value, err)
	}
	var got StringArray
	if err := got.Scan([]byte("{}")); err != nil {
		t.Fatalf("Scan empty array: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("Scan empty array = %#v, want non-nil empty slice", got)
	}
}
