package sexp

import (
	"fmt"
	"reflect"
	"testing"
)

func TestSexp(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"()", "()"},
		{"( )", "()"},
		{"( ( ) )", "(())"},
		{"1", "1"},
		{"+", "+"},
		{"foo", "foo"},
		{"(+   1   15)", "(+ 1 15)"},
		{`
        (define (fact n)
          (if (= n 0)
              1
              (* n (fact (- n 1)))))
        `, "(define (fact n) (if (= n 0) 1 (* n (fact (- n 1)))))"},
	}

	for _, test := range tests {
		assertEqual(t, fmt.Sprint(Parse(test.input)), test.expected)
	}
}

func assertEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
