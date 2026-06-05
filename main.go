package main

import (
	"fmt"
)

func main() {
	fmt.Println(LCS("hlo", "helo"))
}

func LCS(a, b string) string {
	if len(a) == 0 || len(b) == 0 {
		return ""
	}

	newA, lastA := pop(a)
	newB, lastB := pop(b)

	if lastA == lastB {
		return LCS(newA, newB) + string(lastA)
	}

	lcs1 := LCS(a, newB)
	lcs2 := LCS(newA, b)

	if len(lcs1) > len(lcs2) {
		return lcs1
	}
	return lcs2
}

func pop(s string) (string, byte) {
	if s == "" {
		return "", 0
	}
	last := len(s) - 1
	return s[:last], s[last]
}
