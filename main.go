package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		exit("Usage: %s <old-file> <new-file>\n", os.Args[0])
	}

	oldLines, err := readLines(os.Args[1])
	if err != nil {
		exit("ERROR: reading file %q: %s", os.Args[1], err)
	}

	newLines, err := readLines(os.Args[2])
	if err != nil {
		exit("ERROR: reading file %q: %s", os.Args[2], err)
	}

	for _, line := range Diff(oldLines, newLines) {
		fmt.Println(line)
	}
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
	return lcsLinesImpl(l1, l2, 0, 0, make(cacheLines))
}

func lcsLinesImpl(l1, l2 []string, i1, i2 int, cache cacheLines) []string {
	p := newPair(i1, i2)
	if v, ok := cache[p]; ok {
		return v
	}
	result := []string{}

	if i1 >= len(l1) || i2 >= len(l2) {
		cache[p] = result
		return cache[p]
	}

	if l1[i1] == l2[i2] {
		result = append(result, l1[i1])
		result = append(result, lcsLinesImpl(l1, l2, i1+1, i2+1, cache)...)
		cache[p] = result
		return cache[p]
	}

	res1 := lcsLinesImpl(l1, l2, i1+1, i2, cache)
	res2 := lcsLinesImpl(l1, l2, i1, i2+1, cache)

	if len(res1) > len(res2) {
		cache[p] = res1
		return cache[p]
	}
	cache[p] = res2
	return cache[p]
}

func LCS(s1, s2 string) string {
	return lcsImpl(s1, s2, len(s1), len(s2), make(cache))
}

type pair struct {
	n1, n2 int
}

type cache map[pair]string
type cacheLines map[pair][]string

func newPair(n1, n2 int) pair {
	return pair{n1: n1, n2: n2}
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

func readLines(filepath string) (lines []string, err error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

func exit(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format, a...)
	os.Exit(1)
}
