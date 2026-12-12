// 問題URL: https://atcoder.jp/contests/abc480/tasks/abc480_c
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

	n := ni()
	k := ni()
	t := ni()

	var offs []int

	var a []int

	for range n {
		a = append(a, ni())
	}

	slices.Sort(a)

	start := 0
	for _, v := range a {
		if v <= t {
			offs = append(offs, v-start)
			start = v + k
		}
	}

	offs = append(offs, t-start)

	cnt := 0
	for _, v := range offs {
		if v > 0 {
			cnt += v / k
			if v%k > 0 {
				cnt++
			}
		}
	}
	fmt.Fprintln(wr, cnt)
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
