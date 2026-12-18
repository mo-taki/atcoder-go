// 問題URL: https://atcoder.jp/contests/abc482/tasks/abc482_b
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var sc = bufio.NewScanner(os.Stdin)
var wr = bufio.NewWriter(os.Stdout)

func main() {
	defer wr.Flush()
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	sc.Split(bufio.ScanWords)

	var sl [][]string

	for range 5 {
		s := ns()
		v := strings.Split(s, "")
		sl = append(sl, v)
	}

	max := 0
	for i := 0; i < len(sl); i++ {
		cnt := 0
		for j := 0; j < len(sl[0]); j++ {
			if sl[i][j] == "o" {
				cnt++
			}
		}
		if cnt > max {
			max = cnt
		}
	}

	for i := 0; i < len(sl); i++ {
		cnt := 0
		for j := 0; j < len(sl[0]); j++ {
			if sl[j][i] == "o" {
				cnt++
			}
		}
		if cnt > max {
			max = cnt
		}
	}

	cnt := 0
	for j := 0; j < len(sl[0]); j++ {
		if sl[j][j] == "o" {
			cnt++
		}
	}
	if cnt > max {
		max = cnt

	}

	cnt = 0
	for j := 4; j > 0; j-- {
		if sl[j][j] == "o" {
			cnt++
		}
	}
	if cnt > max {
		max = cnt
	}

	fmt.Fprintln(wr, 5-max)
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
