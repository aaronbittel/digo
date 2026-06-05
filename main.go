package main

import (
	"fmt"
)

type pair struct {
	n1, n2 int
}

type cache map[pair]string

func newPair(n1, n2 int) pair {
	return pair{n1: n1, n2: n2}
}

func main() {
	fmt.Println(LCS("This is a test which contains:", "this is the lcs"))
	fmt.Println(LCS("hlo", "helo"))
}

func LCS(a, b string) string {
	return lcsImpl(a, b, len(a), len(b), make(cache))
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
