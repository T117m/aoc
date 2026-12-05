package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(TotalInstructions(TEST)) // 16
	fmt.Println()
	fmt.Println(TotalInstructions(INPUT))
	//fmt.Println(BigInstruction(TEST2)) // 16
}

func TotalInstructions(instructions string) int {
	var n int

	for instruction := range strings.SplitSeq(instructions, "\n") {
		f := fewest(instruction)
		// fmt.Println(instruction, "=", f)
		n += f
	}

	return n
}

func BigInstruction(big string) int {
	instruction := strings.Join(strings.Split(big, "\n"), "")

	return fewest(instruction)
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

	if len(needed) == 0 {
		return 1
	}

	var uniq []rune
	for r := range needed {
		uniq = append(uniq, r)
	}

	forgeInstructions := func(fl int) []string {
		var (
			res     []string
			current strings.Builder
			used    = make([]int, len(uniq))

			backtrack func(int, int)
		)

		backtrack = func(pos, distinct int) {
			if fl-pos < len(uniq)-distinct {
				return
			}

			if pos == fl {
				res = append(res, current.String())
				return
			}

			for i, r := range uniq {
				current.WriteRune(r)

				newPos := pos + 1
				newDis := distinct

				if used[i] == 0 {
					newDis += 1
				}

				used[i] += 1
				backtrack(newPos, newDis)
				used[i] -= 1

				temp := current.String()
				current.Reset()
				current.WriteString(temp[:len(temp)-1])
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

	for f := len(uniq); ; f++ {
		for _, v := range forgeInstructions(f) {
			if check(printer(v, l)) {
				return f
			}
		}
	}
}

func printer(instruction string, length int) string {
	var sb strings.Builder

	for sb.Len() < length {
		sb.WriteString(instruction)
	}

	return sb.String()[:length]
}
