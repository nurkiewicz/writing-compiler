package main

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse("2 + 3 * -4")
	if err != nil {
		t.Fatal(err)
	}
	want := Expression{First: 2, Terms: []Term{{'+', 3}, {'*', -4}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	for _, input := range []string{
		"", "   ", "3 +", "+", "- 4", "3 4", "3 + * 4", "3 & 4", "3 + 4 5",
		"2147483648 + 1", "1 + -2147483649", "1.5 + 2", "hello", "+ 2", "2 + * 3", "3 +\t", "1 ++ 2",
	} {
		if _, err := Parse(input); err == nil {
			t.Errorf("Parse(%q) expected error", input)
		}
	}
}
