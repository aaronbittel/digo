package main

import (
	"fmt"
	"os"
	"strings"
)

type pair struct {
	n1, n2 int
}

type cache map[pair]string

func newPair(n1, n2 int) pair {
	return pair{n1: n1, n2: n2}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file> <file>\n", os.Args[0])
		os.Exit(1)
	}

	linesFrom, err := readLines(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: reading file %q: %s", os.Args[1], err)
		os.Exit(1)
	}

	linesTo, err := readLines(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: reading file %q: %s", os.Args[2], err)
		os.Exit(1)
	}

	for _, line := range Diff(linesFrom, linesTo) {
		fmt.Println(line)
	}
}

func readLines(filepath string) (lines []string, err error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

func Diff(from, to []string) []string {
	result := make([]string, 0, len(to)*2)
	lcs := LCSLines(from, to)

	var i, j int
	for _, align := range lcs {
		for from[i] != align || to[j] != align {
			if from[i] != align {
				result = append(result, fmt.Sprintf("< %s", from[i]))
				i++
			}
			if to[j] != align {
				result = append(result, fmt.Sprintf("> %s", to[j]))
				j++
			}
		}
		i++
		j++
	}

	for i < len(from) || j < len(to) {
		if i < len(from) {
			result = append(result, fmt.Sprintf("< %s", from[i]))
			i++
		}
		if j < len(to) {
			result = append(result, fmt.Sprintf("> %s", to[j]))
			j++
		}
	}

	return result
}

func LCSLines(l1, l2 []string) []string {
	result := []string{}

	if len(l1) == 0 || len(l2) == 0 {
		return result
	}

	if l1[0] == l2[0] {
		result = append(result, l1[0])
		return append(result, LCSLines(l1[1:], l2[1:])...)
	}

	res1 := LCSLines(l1[1:], l2)
	res2 := LCSLines(l1, l2[1:])

	if len(res1) > len(res2) {
		return res1
	}
	return res2
}

func LCS(s1, s2 string) string {
	return lcsImpl(s1, s2, len(s1), len(s2), make(cache))
}

func lcsImpl(s1, s2 string, n1, n2 int, cache cache) string {
	p := newPair(n1, n2)
	if v, ok := cache[p]; ok {
		return v
	}

	if n1 == 0 || n2 == 0 {
		cache[p] = ""
		return cache[p]
	}

	if s1[n1-1] == s2[n2-1] {
		cache[p] = lcsImpl(s1, s2, n1-1, n2-1, cache) + string(s1[n1-1])
		return cache[p]
	}

	lcs1 := lcsImpl(s1, s2, n1-1, n2, cache)
	lcs2 := lcsImpl(s1, s2, n1, n2-1, cache)

	if len(lcs1) > len(lcs2) {
		cache[p] = lcs1
		return cache[p]
	}

	cache[p] = lcs2
	return cache[p]
}
