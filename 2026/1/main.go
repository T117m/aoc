package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("--- Part One ---")
	a, b, c := ThreeMostCommon(TEST)
	fmt.Println(a, b, c)
	fmt.Println(a * b * c)

	x, y, z := ThreeMostCommon(INPUT)
	fmt.Println(x, y, z)
	fmt.Println(x * y * z)

	fmt.Println("--- Part Two ---")
	e, f, g := ThreeLeastCommon(TEST)
	fmt.Println(e, f, g)
	fmt.Println(e * f * g)

	i, j, k := ThreeLeastCommon(INPUT)
	fmt.Println(i, j, k)
	fmt.Println(i * j * k)
}

func ThreeMostCommon(list string) (id0, id1, id2 int) {
	var (
		res []string
		parsed, n = parseList(list)
	)

	for i := n-1; i >= 0; i-- {
		if set, ok := parsed[i]; ok {
			for _, id := range set {
				res = append(res, id)
				if len(res) == 3 {
					id0, _ = strconv.Atoi(res[0])
					id1, _ = strconv.Atoi(res[1])
					id2, _ = strconv.Atoi(res[2])

					return id0, id1, id2
				}
			}
		}
	}

	return id0, id1, id2
}

func ThreeLeastCommon(list string) (id0, id1, id2 int) {
	var (
		res []string
		parsed, n = parseList(list)
	)

	for i := range n {
		if set, ok := parsed[i]; ok {
			for _, id := range set {
				res = append(res, id)
				if len(res) == 3 {
					id0, _ = strconv.Atoi(res[0])
					id1, _ = strconv.Atoi(res[1])
					id2, _ = strconv.Atoi(res[2])

					return id0, id1, id2
				}
			}
		}
	}

	return id0, id1, id2
}

func parseList(list string) (parsed map[int][]string, n int) {
	var (
		ids      = strings.Split(list, "\n")
		count    = make(map[string]int, 1000)
		inverted = make(map[int][]string, len(ids))
	)

	for _, id := range ids {
		count[id]++
	}

	for id, c := range count {
		inverted[c] = append(inverted[c], id)
	}

	return inverted, len(ids)
}
