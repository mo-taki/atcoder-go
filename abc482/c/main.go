// 問題URL: https://atcoder.jp/contests/abc482/tasks/abc482_c
package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

var sc = bufio.NewScanner(os.Stdin)
var wr = bufio.NewWriter(os.Stdout)

func main() {
	defer wr.Flush()
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	sc.Split(bufio.ScanWords)

	ni()
	ni()
	n := ni()
	q := ni()

	var r []int
	var c []int
	for range n {
		r = append(r, ni())
		c = append(c, ni())
	}

	slices.Sort(r)
	slices.Sort(c)

	for range q {
		q1 := ni()
		q2 := ni()
		q3 := ni()

		if q1 == 1 {
			min, _ := slices.BinarySearch(r, q2)

			max, _ := slices.BinarySearch(r, q3+1)

			fmt.Fprintln(wr, max-min)
		} else {
			min, _ := slices.BinarySearch(c, q2)

			max, _ := slices.BinarySearch(c, q3+1)

			fmt.Fprintln(wr, max-min)
		}
	}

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
