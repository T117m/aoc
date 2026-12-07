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
)

func main() {
	fmt.Println(BruteForce(TEST)) // 4268
	fmt.Println()
	fmt.Println(BruteForce(INPUT))
	fmt.Println()
	fmt.Println(FruteBorce(TEST)) // 35332647
	fmt.Println()
	fmt.Println(FruteBorce(INPUT))
}

func FruteBorce(intput string) int {
	var (
		sum int

		starts []string
		btns = strings.Split(intput, " ")

		results = make(map[int]struct{}, 10000)
	)

	for _, btn := range btns {
		if !strings.ContainsAny(btn, "*/ob") {
			starts = append(starts, btn)
		}
	}

	for _, btn := range btns {
		res := microwave(0, []string{btn})
		results[res] = struct{}{}
	}

	for prevLen := len(results); ; {
		for r := range results {
			for _, btn := range btns {
				res := microwave(r, []string{btn})
				results[res] = struct{}{}
			}
		}

		rl := len(results)
		if rl == prevLen {
			break
		} else {
			prevLen = rl
		}
	}

	for i := range results {
		sum += i
	}

	return sum
}

func BruteForce(input string) int {
	var (
		n int

		starts []string
		btns   = strings.Split(input, " ")

		results = make(map[int]int, 1000)
	)

	for _, btn := range btns {
		if !strings.ContainsAny(btn, "*/ob") {
			starts = append(starts, btn)
		}
	}

	for _, btn := range btns {
		res := microwave(0, []string{btn})
		results[res]++
	}

	for _, pair := range forgeSets(starts, btns, 2) {
		res := microwave(0, pair)
		results[res]++
	}

	for _, set := range forgeSets(starts, btns, 3) {
		res := microwave(0, set)
		results[res]++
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

func microwave(init int, btns []string) int {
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
			n := m * btoi()
			if n < 10000 {
				itob(n)
			}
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
			if len(newRes) > 4 {
				return
			}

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

	itob(init)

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

			if len(resBuf) < 4 {
				resBuf = append(resBuf, n)
			}
		}
	}

	if len(resBuf) < 1 {
		return 0
	}

	return btoi()
}
