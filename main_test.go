package main

import (
	"slices"
	"strings"
	"testing"
)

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

func TestLCSLines(t *testing.T) {
	testCases := []struct {
		name   string
		l1, l2 []string
		want   []string
	}{
		{name: "both empty", l1: []string{}, l2: []string{}, want: []string{}},
		{name: "left empty", l1: []string{}, l2: []string{"a", "b"}, want: []string{}},
		{name: "right empty", l1: []string{"a", "b"}, l2: []string{}, want: []string{}},
		{
			name: "no common lines",
			l1:   []string{"a", "b", "c"},
			l2:   []string{"x", "y", "z"},
			want: []string{}},
		{
			name: "identical inputs",
			l1:   []string{"a", "b", "c"},
			l2:   []string{"a", "b", "c"},
			want: []string{"a", "b", "c"},
		},
		{
			name: "single middle match",
			l1:   []string{"a", "X", "b"},
			l2:   []string{"1", "X", "2"},
			want: []string{"X"},
		},
		{
			name: "multiple matching candidates",
			l1:   []string{"a", "b", "c", "d"},
			l2:   []string{"b", "a", "c", "d"},
			want: []string{"a", "c", "d"},
		},
		{
			name: "repeated lines",
			l1:   []string{"a", "b", "a", "c"},
			l2:   []string{"b", "a", "c"},
			want: []string{"b", "a", "c"},
		},
		{
			name: "order matters",
			l1:   []string{"a", "b", "c"},
			l2:   []string{"c", "b", "a"},
			want: []string{"a"},
		},
		{
			name: "skewed growth",
			l1:   []string{"a", "a", "a", "a", "a"},
			l2:   []string{"a"},
			want: []string{"a"},
		},
		{
			name: "common prefix then divergence",
			l1:   []string{"a", "b", "c", "x", "y"},
			l2:   []string{"a", "b", "c", "u", "v"},
			want: []string{"a", "b", "c"},
		},
		{
			name: "minor edit breaks line",
			l1:   []string{"hello world", "foo bar", "baz qux"},
			l2:   []string{"hello world!", "foo bar", "baz qux"},
			want: []string{"foo bar", "baz qux"},
		},
		{
			name: "single common line",
			l1:   []string{"This is a test which contains:", "this is the lcs"},
			l2:   []string{"this is the lcs", "we're testing"},
			want: []string{"this is the lcs"},
		},
		{
			name: "coding challenges example",
			l1: []string{
				"Coding Challenges helps you become a better software engineer through that build real applications.",
				"I share a weekly coding challenge aimed at helping software engineers level up their skills through deliberate practice.",
				"I’ve used or am using these coding challenges as exercise to learn a new programming language or technology.",
				"Each challenge will have you writing a full application or tool. Most of which will be based on real world tools and utilities.",
			},
			l2: []string{
				"Helping you become a better software engineer through coding challenges that build real applications.",
				"I share a weekly coding challenge aimed at helping software engineers level up their skills through deliberate practice.",
				"These are challenges that I’ve used or am using as exercises to learn a new programming language or technology.",
				"Each challenge will have you writing a full application or tool. Most of which will be based on real world tools and utilities.",
			},
			want: []string{
				"I share a weekly coding challenge aimed at helping software engineers level up their skills through deliberate practice.",
				"Each challenge will have you writing a full application or tool. Most of which will be based on real world tools and utilities.",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(testName(tc.name), func(t *testing.T) {
			got := LCSLines(tc.l1, tc.l2)
			if !slices.Equal(got, tc.want) {
				t.Logf("%q: LCSLines mismtach", tc.name)
				printDiff(t, got, tc.want)
				t.Fail()
			}
		})
	}
}

func TestDiff(t *testing.T) {
	testCases := []struct {
		name           string
		from, to, want []string
	}{
		{
			name: "exact match",
			from: []string{"aaa"},
			to:   []string{"aaa"},
			want: []string{},
		},
		{
			name: "one line diff",
			from: []string{"aaa"},
			to:   []string{"aab"},
			want: []string{"< aaa", "> aab"},
		},
		{
			name: "line against empty line",
			from: []string{"aaa"},
			to:   []string{""},
			want: []string{"< aaa", "> "},
		},
		{
			name: "removing line",
			from: []string{"aaa"},
			to:   []string{},
			want: []string{"< aaa"},
		},
		{
			name: "adding line",
			from: []string{},
			to:   []string{"aaa"},
			want: []string{"> aaa"},
		},
		{
			name: "removing lines",
			from: []string{"aaa", "aaa", "aab"},
			to:   []string{},
			want: []string{"< aaa", "< aaa", "< aab"},
		},
		{
			name: "removing lines",
			from: []string{},
			to:   []string{"aaa", "aaa", "aab"},
			want: []string{"> aaa", "> aaa", "> aab"},
		},
		{
			name: "inserted line",
			from: []string{"A", "B", "C"},
			to:   []string{"A", "D", "B", "C"},
			want: []string{"> D"},
		},
		{
			name: "coding challenges example",
			from: []string{
				"Coding Challenges helps you become a better software engineer through that build real applications.",
				"I share a weekly coding challenge aimed at helping software engineers level up their skills through deliberate practice.",
				"I’ve used or am using these coding challenges as exercises to learn a new programming language or technology.",
				"Each challenge will have you writing a full application or tool. Most of which will be based on real world tools and utilities.",
			},
			to: []string{
				"Helping you become a better software engineer through coding challenges that build real applications.",
				"I share a weekly coding challenge aimed at helping software engineers level up their skills through deliberate practice.",
				"These are challenges that I’ve used or am using as exercises to learn a new programming language or technology.",
				"Each challenge will have you writing a full application or tool. Most of which will be based on real world tools and utilities.",
			},
			want: []string{
				"< Coding Challenges helps you become a better software engineer through that build real applications.",
				"> Helping you become a better software engineer through coding challenges that build real applications.",
				"< I’ve used or am using these coding challenges as exercises to learn a new programming language or technology.",
				"> These are challenges that I’ve used or am using as exercises to learn a new programming language or technology.",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(testName(tc.name), func(t *testing.T) {
			got := Diff(tc.from, tc.to)
			if !slices.Equal(got, tc.want) {
				printDiff(t, got, tc.want)
				t.Fail()
			}
		})
	}
}

func testName(name string) string {
	return strings.Join(strings.Fields(name), "-")
}

func printDiff(t *testing.T, got, want []string) {
	max := max(len(want), len(got))

	for i := 0; i < max; i++ {
		var w, g string

		if i < len(want) {
			w = want[i]
		}
		if i < len(got) {
			g = got[i]
		}

		switch {
		case w == g:
			t.Logf("  %s", w)
		default:
			t.Logf("- %s", w)
			t.Logf("+ %s", g)
		}
	}
}

func lines(l []string) string {
	return strings.Join(l, "\n")
}
