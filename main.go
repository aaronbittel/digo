package main

import (
	"fmt"
)

func main() {
	fmt.Println(LCS("hlo", "helo"))
}

func LCS(a, b string) string {
	return lcsImpl(a, b, len(a), len(b))
}

func lcsImpl(s1, s2 string, n1, n2 int) string {
	if n1 == 0 || n2 == 0 {
		return ""
	}

	if s1[n1-1] == s2[n2-1] {
		return lcsImpl(s1, s2, n1-1, n2-1) + string(s1[n1-1])
	}

	lcs1 := lcsImpl(s1, s2, n1-1, n2)
	lcs2 := lcsImpl(s1, s2, n1, n2-1)

	if len(lcs1) > len(lcs2) {
		return lcs1
	}
	return lcs2
}
