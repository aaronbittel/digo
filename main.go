package main

type pair struct {
	n1, n2 int
}

type cache map[pair]string

func newPair(n1, n2 int) pair {
	return pair{n1: n1, n2: n2}
}

func main() {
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
