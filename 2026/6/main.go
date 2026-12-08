package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(FindMiddle(TEST)) // 6
	fmt.Println(FindMiddle(INPUT))
}

func FindMiddle(manual string) string {
	var (
		cons = make(map[string][]string, 2000)
		cc   = make(map[string]int, 2000)
	)

	// build connections map
	for con := range strings.SplitSeq(manual, "\n") {
		var (
			inst = strings.Split(con, "-")
			l, r = inst[0], inst[1]
		)

		for id := range strings.SplitSeq(r, ",") {
			cons[l] = append(cons[l], id)
			cons[id] = append(cons[id], l)
		}
	}

	// count connectrions initial
	for id, ids := range cons {
		cc[id] = len(ids)
	}

	// sum adjecent connections' counts until one unique arises
	for {
		// check for unique
		checkmap := make(map[int]struct {	// this is really ugly but idk how
			n  int				// to make it less ugly while
			id string			// maintaining the same efficiency
		}, 2000)

		for i, c := range cc {
			checkmap[c] = struct {
				n  int
				id string
			}{
				n:  checkmap[c].n + 1,
				id: i,
			}
		}

		for _, v := range checkmap {
			if v.n == 1 {
				return v.id
			}
		}

		// sum
		ncc := make(map[string]int, 2000)
		for i, ids := range cons {
			ncc[i] = cc[i]
			for _, id := range ids {
				ncc[i] += cc[id]
			}
		}

		// update counts
		cc = ncc
	}
}
