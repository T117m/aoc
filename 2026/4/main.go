package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(TotalInstructions(TEST)) // 16
	fmt.Println()
	fmt.Println(TotalInstructions(INPUT))
	fmt.Println()
	fmt.Println(BigInstruction(TEST2)) // 16
	fmt.Println()
	fmt.Println(BigInstruction(INPUT))
}

func TotalInstructions(instructions string) int {
	var n int

	for instruction := range strings.SplitSeq(instructions, "\n") {
		f := newFewest(instruction)
		n += f
	}

	return n
}

func BigInstruction(big string) int {
	instruction := strings.Join(strings.Split(big, "\n"), "")

	return newFewest(instruction)
}

// repeatedly split instruction into parts and check if they are equal to each
// other. the one with the most "equals" and shortest length is the answer
func newFewest(instruction string) int {
	var (
		l = len(instruction)
		s = instruction
		n int

		needed = make(map[rune]struct{}, l)
	)

	for _, r := range instruction {
		if r != '?' {
			needed[r] = struct{}{}
		}
	}

	lnd := len(needed)

	if lnd <= 1 {
		return 1
	}

	for i := 1; i < l; i++ {
		var (
			set []string
			end int
		)

		for j := 0; j+i < l; j += i {
			set = append(set, instruction[j:j+i])
			end = j+i
		}

		set = append(set, fillWildCards(instruction[end:], len(set[0])))

		if ok, cn := qualify(set); ok {
			if n <= cn && len(s) >= len(set[0]) {
				n = cn
				s = set[0]
			} 
		}
	}

	lns := len(s)
	if lnd > lns {
		return lnd
	}

	return lns
}

func qualify(set []string) (bool, int) {
	var n int

	for i := range set {
		for j := i; j < len(set); j++ {
			if !checkWildCards(set[i], set[j]) {
				return false, 0
			}
			n++
		}
	}

	return true, n
}

func fillWildCards(s string, n int) string {
	var sb strings.Builder
	sb.WriteString(s)

	for sb.Len() != n {
		sb.WriteRune('?')
	}

	return sb.String()
}

func checkWildCards(a, b string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] && a[i] != '?' && b[i] != '?' {
			return false
		}
	}

	return true
}

func fewest(instruction string) int {
	var (
		l      = len(instruction)
		needed = make(map[rune][]int, l)
	)

	for i, r := range instruction {
		if r != '?' {
			needed[r] = append(needed[r], i)
		}
	}

	if len(needed) <= 1 {
		return 1
	}

	var uniq []rune
	for r := range needed {
		uniq = append(uniq, r)
	}

	forgeInstructions := func(fl int) []string {
		var (
			res     []string
			current []rune
			used    = make([]int, len(uniq))

			backtrack func(int, int)
		)

		backtrack = func(pos, distinct int) {
			if fl-pos < len(uniq)-distinct {
				return
			}

			if pos == fl {
				res = append(res, string(current))
				return
			}

			for i, r := range uniq {
				current = append(current, r)

				newPos := pos + 1
				newDis := distinct

				if used[i] == 0 {
					newDis += 1
				}

				used[i] += 1
				backtrack(newPos, newDis)
				used[i] -= 1

				current = current[:len(current)-1]
			}
		}

		backtrack(0, 0)

		return res
	}

	check := func(given string) bool {
		for r, idxs := range needed {
			for _, i := range idxs {
				if given[i] != byte(r) {
					return false
				}
			}
		}

		return true
	}

	for f := len(uniq); f <= l; f++ {
		for _, v := range forgeInstructions(f) {
			if check(printer(v, l)) {
				return f
			}
		}
	}

	return 0
}

func printer(instruction string, length int) string {
	var sb strings.Builder

	for sb.Len() < length {
		sb.WriteString(instruction)
	}

	return sb.String()[:length]
}
