// 問題URL: https://atcoder.jp/contests/abc475/tasks/abc475_b
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var sc = bufio.NewScanner(os.Stdin)
var wr = bufio.NewWriter(os.Stdout)

func main() {
	defer wr.Flush()
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	sc.Split(bufio.ScanWords)

	n := ni()

	hyaku := 0
	juu := 0
	ichi := 0

	for range n {
		a := ni()

		oturi := 1000 - (a % 1000)

		i := oturi
		ichi += i % 10
		i = i / 10

		juu += i % 10
		i = i / 10

		hyaku += i % 10
		i = i / 10

	}

	fmt.Fprintln(wr, ichi, juu, hyaku)
}

func ns() string  { sc.Scan(); return sc.Text() }
func ni() int     { i, _ := strconv.Atoi(ns()); return i }
func nf() float64 { f, _ := strconv.ParseFloat(ns(), 64); return f }
func nis(n int) []int {
	a := make([]int, n)
	for i := range a {
		a[i] = ni()
	}
	return a
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func digitSum(x int) int {
	s := 0
	for ; x > 0; x /= 10 {
		s += x % 10
	}
	return s
}
func isEven(x int) bool {
	return x%2 == 0
}
