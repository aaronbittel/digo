package main

import "testing"

func TestLCS(t *testing.T) {
	testCases := []struct {
		a    string
		b    string
		want string
	}{
		{a: "ABCDEF", b: "ABCDEF", want: "ABCDEF"},
		{a: "ABC", b: "XYZ", want: ""},
		{a: "AABCXY", b: "XYZ", want: "XY"},
		{a: "AABCXY", b: "XYZ", want: "XY"},
		{a: "", b: "", want: ""},
		{a: "ABCD", b: "AC", want: "AC"},
	}

	for _, tc := range testCases {
		got := LCS(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("expected %q, got %q", tc.want, got)
		}
	}
}
