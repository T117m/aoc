package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(
		CountSquares(TEST1), // 1
		CountSquares(TEST2), // 1
		CountSquares(TEST3), // 1
		CountSquares(TEST4), // 1
	)
	fmt.Println()
	fmt.Println(
		CountSquares(TEST5), // 2
		CountSquares(TEST6), // 2
		CountSquares(TEST7), // 2
		CountSquares(TEST8), // 2
	)
	fmt.Println()
	fmt.Println(CountSquares(TEST9)) // 5
	fmt.Println()
	fmt.Println(CountSquares(TEST10)) // 30
	fmt.Println()
	fmt.Println(CountSquares(INPUT))
	fmt.Println()

	fmt.Println()
	fmt.Println(
		CountRotatedSquares(TEST11), // 1
		CountRotatedSquares(TEST12), // 1
		CountRotatedSquares(TEST13), // 1
		CountRotatedSquares(TEST14), // 1
	)
	fmt.Println()
	fmt.Println(
		CountRotatedSquares(TEST15), // 6
		CountRotatedSquares(TEST16), // 6
	)
	fmt.Println()
	fmt.Println(CountRotatedSquares(TEST17)) // 5
	fmt.Println()
	fmt.Println(CountRotatedSquares(TEST18)) // 196
	fmt.Println()
	fmt.Println(CountRotatedSquares(INPUT))
}

func CountRotatedSquares(m string) int {
	var (
		n int

		side   = strings.Count(m, "\n") + 1
		stride = side + 1

		squaresAt = func(i, j int) int {
			var (
				subn int

				maxRight = side - (i + 1)
				maxDown  = side - (j + 1)

				hasSquare = func(x, y int) bool {
					bx, by := i+x, j+y
					cx, cy := i+x-y, j+y+x
					ex, ey := i-y, j+x

					if bx < 0 || bx >= side || by < 0 || by >= side {
						return false
					}
					if cx < 0 || cx >= side || cy < 0 || cy >= side {
						return false
					}
					if ex < 0 || ex >= side || ey < 0 || ey >= side {
						return false
					}

					return m[bx+by*stride] == '#' &&
						m[cx+cy*stride] == '#' &&
						m[ex+ey*stride] == '#'
				}
			)

			for dy := 0; dy <= maxDown; dy++ {
				for dx := 1; dx <= maxRight; dx++ {
					if hasSquare(dx, dy) {
						subn++
					}
				}
			}

			return subn
		}
	)

	for j := range side {
		for i := range side {
			if m[i+j*stride] == '#' {
				n += squaresAt(i, j)
			}
		}
	}

	return n
}

func CountSquares(m string) int {
	var (
		n int

		side   = strings.Count(m, "\n") + 1
		stride = side + 1

		squaresAt = func(i, j int) int {
			var (
				subn    int
				maxSize = (side - max(i, j))

				hasSquare = func(size int) bool {
					return m[(i+size)*stride+j] == '#' &&
						m[i*stride+j+size] == '#' &&
						m[(i+size)*stride+j+size] == '#'
				}
			)

			for k := 1; k < maxSize; k++ {
				if hasSquare(k) {
					subn++
				}
			}

			return subn
		}
	)

	for j := range side {
		for i := range side {
			if m[j+i*stride] == '#' {
				n += squaresAt(i, j)
			}
		}
	}

	return n
}
