package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	TEST  = "[9] [*9] [/2] [1->9] [oct] [bksp]"
	INPUT = "[6] [bksp] [*8] [9] [1->9] [0->4] [/3] [*9] [oct]"
	LOL   = "[9] [*9] [/2] [1->9] [oct] [bksp] [6] [bksp] [*8] [9] [1->9] [0->4] [/3] [*9] [oct]"
)

func main() {
	fmt.Println(bruteforce(TEST)) // 4268
	fmt.Println()
	fmt.Println(bruteforce(INPUT))
}

func bruteforce(input string) int {
	var (
		n int

		starts []string
		btns   = strings.Split(input, " ")

		results = make(map[int][]string, 1000)
	)

	for _, btn := range btns {
		if !strings.ContainsAny(btn, "*/ob") {
			starts = append(starts, btn)
		}
	}

	for _, btn := range btns {
		res := microwave([]string{btn})
		results[res] = append(results[res], btn)
	}

	for _, pair := range forgeSets(starts, btns, 2) {
		res := microwave(pair)
		results[res] = append(results[res], strings.Join(pair, " "))
	}

	for _, set := range forgeSets(starts, btns, 3) {
		res := microwave(set)
		results[res] = append(results[res], strings.Join(set, " "))
	}

	for i := range results {
		n += i
	}

	return n
}

func forgeSets(starts, rest []string, top int) [][]string {
	var (
		sets  [][]string
		forge func([]string, []string) [][]string
	)

	forge = func(prev, opts []string) [][]string {
		if len(prev) == top {
			return [][]string{prev}
		}

		var res [][]string

		for _, opt := range opts {
			next := append(prev, opt)
			res = append(res, forge(next, opts)...)
		}

		return res
	}

	for _, start := range starts {
		sets = append(sets, forge([]string{start}, rest)...)
	}

	return sets
}

func microwave(btns []string) int {
	var (
		resBuf = []int{0}

		btoi = func() int {
			var res int

			for i, v := range resBuf {
				d := int(math.Pow10(len(resBuf) - 1 - i))
				res += v * d
			}

			return res
		}

		itob = func(x int) {
			div := 1
			resBuf = []int{}

			for x/div >= 10 {
				div *= 10
			}

			for div > 0 {
				resBuf = append(resBuf, (x/div)%10)
				div /= 10
			}
		}

		mult = func(m int) {
			itob(m * btoi())
		}

		divd = func(d int) {
			if d != 0 {
				itob(btoi() / d)
			}
		}

		repl = func(x, y int) {
			for i, n := range resBuf {
				if n == x {
					resBuf[i] = y
				}
			}
		}

		oct = func() {
			newRes := strconv.FormatInt(int64(btoi()), 8)
			resBuf = make([]int, len(newRes))

			for i := range newRes {
				r, _ := strconv.Atoi(string(newRes[i]))
				resBuf[i] = r
			}
		}

		bksp = func() {
			lrb := len(resBuf)
			if lrb > 0 {
				if lrb == 1 {
					resBuf[0] = 0
				} else {
					resBuf = resBuf[:lrb-1]
				}
			}
		}
	)

	for _, btn := range btns {
		switch {
		case strings.ContainsRune(btn, '*'):
			n, _ := strconv.Atoi(btn[2 : len(btn)-1])
			mult(n)

		case strings.ContainsRune(btn, '/'):
			d, _ := strconv.Atoi(btn[2 : len(btn)-1])
			divd(d)

		case strings.ContainsRune(btn, '-'):
			splitted := strings.Split(btn, "->")
			x, _ := strconv.Atoi(splitted[0][1:])
			y, _ := strconv.Atoi(splitted[1][:len(splitted)-1])

			repl(x, y)

		case strings.ContainsRune(btn, 'o'):
			oct()

		case strings.ContainsRune(btn, 'b'):
			bksp()

		default:
			n, _ := strconv.Atoi(btn[1 : len(btn)-1])

			resBuf = append(resBuf, n)
		}
	}

	if len(resBuf) < 1 {
		return 0
	}

	return btoi()
}
