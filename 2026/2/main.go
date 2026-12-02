package main

import "fmt"

const (
	WAYPOINTS = "roygbv"

	TEST1 = "roygbv"
	TEST2 = "vbgyor"
	TEST3 = "vvvvvv"

	TEST4 = "vrvbvg"
	TEST5 = "groovyyoyo"
	TEST6 = "roygbvroygbvroygbv"

	INPUT = "vvbbyobvroovbrvbyvrbbovobrybvbrvoyorrvbrvroybyoyyvyvrooyoyrobrrrboyvorybybyvbobyoyyvboybbrrobvboyorrovyyobrybovbovrvbvbvvbboyrbvyrbvvoybybvbrobyvvrvovooyyboovybbvyrbovrvyvvbvvvvbrboborvrbbvvbybovoryoboobyvvyvbvryyoooorbovbovorbrbrybrovbrbbyvrbbvbbyvboororrbobbyororryrovbobbovobyroybryvvybbbrybvobyvoyyrrbrvbroovryoybroybvybbbbryvoborbvbboovboovrrvvbbyorbboyvroorobyobyovyrboboyvbvyrvroyyvyvvovrvvvbbvbbbbvbobvvrbroyooryobvoyvyovroyybvyyyoovvborbobyrorrbrryvyyyvovvvyvbbyrrvoybobyrobobbobvyovvryvvbbobrrbrbyybooorbboybbrryvvrbbbovyyvvbboobbrvrvobvyvvvrvbrrvvyobyvvrbboyoobobyvyybvoyoobrbvbrrvrbrvbyyyyvrrbyovovvbobyoobvoyrryrryorvrvvbboboyyvobrvybvovovbryyyoobrvrybbryrrbrorvvrvoorbboyooyrvboyooooyoyrorboybbbbbbyvvrrrovbyybvryoryovvvrbbbbrbrryooryryobvbvvvybbbbrrrrbbooobrbyobybbboyoryrvobryboyvbryorrbryoyrrvoyyvbvoyvbvyoyvrbooorvbryoooorvrobobbbrybyvyovvoyyyvoboybyorrooyyvvvobyoybovvborrvyvvbbyvybryooobyvyobbyrbv"
)

var POSITIONS = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	fmt.Println(Travel(TEST1)) // 11
	fmt.Println(Travel(TEST2)) // 30
	fmt.Println(Travel(TEST3)) // 35
	fmt.Println(Travel(INPUT))
	fmt.Println()
	fmt.Println(RearrangeTravel(TEST4)) // 33
	fmt.Println(RearrangeTravel(TEST5)) // 55
	fmt.Println(RearrangeTravel(TEST6)) // 103
	fmt.Println(RearrangeTravel(INPUT))
}

func Travel(instruction string) int {
	var (
		t  int
		at = 'r'
	)

	for _, to := range instruction {
		t += distance(at, to)
		at = to
	}

	return t
}

func RearrangeTravel(instruction string) int {
	var (
		opts     = make(map[rune]int, len(WAYPOINTS))
		furthest = func(at rune) (rune, int) {
			var (
				m int
				f rune
			)

			for r, amt := range opts {
				if amt > 0 {
					d := distance(at, r)
					if d >= m {
						f = r
						m = d
					}
				}
			}

			return f, m
		}

		n  int
		at = 'r'
	)

	for _, r := range instruction {
		opts[r]++
	}

	for range len(instruction) {
		f, m := furthest(at)
		opts[f]--
		at = f
		n += m
	}

	return n
}

func distance(at, to rune) int {
	if at == to {
		return 6
	}

	var d int

	for i := POSITIONS[at]; i <= len(WAYPOINTS); i++ {
		if i > len(WAYPOINTS)-1 {
			i = 0
		}
		if rune(WAYPOINTS[i]) == to {
			break
		}
		d++
	}

	return d
}
