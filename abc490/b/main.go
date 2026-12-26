// 問題URL: https://atcoder.jp/contests/abc490/tasks/abc490_b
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

	var a []int
	var b []int

	for range n {
		a = append(a, ni())
	}

	for range n {
		b = append(b, ni())
	}

	cnt := 0
	for range n {
		c := count(a, b, n)
		if cnt < c {
			cnt = c
		}

		tmp := b[0]
		b = b[1:]
		b = append(b, tmp)
	}

	fmt.Fprintln(wr, cnt)
}

func count(a, b []int, n int) int {
	cnt := 0
	for i := range n {
		if a[i] == b[i] {
			cnt++
		}
	}
	return cnt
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
