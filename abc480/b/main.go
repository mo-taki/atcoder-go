// 問題URL: https://atcoder.jp/contests/abc480/tasks/abc480_b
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
	m := ni()

	s := make(map[string]int)
	var t []string

	names := make([]string, n)
	for i := range n {
		names[i] = ns()
		s[names[i]] = 0
	}

	for range m {
		t = append(t, ns())
	}

	for _, v := range t {
		if _, ok := s[v]; ok {
			s[v] += 1
			continue
		}

		cond := ""
		cnt := 0
		for _, name := range names {
			if oneDiff(name, v) {
				cnt++
				cond = name
			}
		}
		if cnt == 1 {
			s[cond]++
		}
	}

	for _, name := range names {
		fmt.Fprintln(wr, s[name])
	}
}
func oneDiff(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	cnt := 0
	for i := range a {
		if a[i] != b[i] {
			cnt++
		}
	}

	if cnt == 1 {
		return true
	}
	return false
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
