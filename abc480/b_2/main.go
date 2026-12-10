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

	sm := make(map[string]int)
	var ts []string
	var names []string

	for range n {
		s := ns()
		sm[s] = 0
		names = append(names, s)
	}

	for range m {
		ts = append(ts, ns())
	}

	for _, v := range ts {
		if _, ok := sm[v]; ok {
			sm[v]++
			continue
		}

		cond := ""
		cnt := 0

		for k := range sm {
			if oneDiff(v, k) {
				cond = k
				cnt++
			}
		}
		if cnt == 1 {
			sm[cond]++
		}
	}

	for _, v := range names {
		fmt.Fprintln(wr, sm[v])
	}

}

func oneDiff(a, b string) bool {
	if len(a) != len(b) {
		return false
	}

	dCnt := 0
	for i := range a {
		if a[i] != b[i] {
			dCnt++
		}
	}
	if dCnt == 1 {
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
