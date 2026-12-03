package main

import (
	"fmt"
	"strings"
)

var positions = map[string]int{
	"r": 1,
	"o": 2,
	"y": 3,
	"g": 4,
	"b": 5,
	"v": 6,
}

var program = "bgoogvbbggggbbbooovvbbggobroovrobbbbrgrbbgbgbvbbbgrvgbggvbvvrovorbgvbvbrbobvvobgbbgbgorvbgrgrgvgorbrrbroobgvgbbogvvrvvrbvoovorgovbvbbrvrrbvrvbrrbgbgbvrbggoroobbvovbgvvovvbovbvgoovbvvvovrrobobvovggbvrovvgbvovgrrovggbvggvrogorbogvoorbvvbvbovrrobbrorvgvggvrrgrogvorvorobbvrvrogovrgbobbrbbvgogogorgbbgvrvobvrvovbrvvrvoooovrrvgvgboobrgobbrbovorgbvbgbbbrbgbrorogrobobgbogvvrrovrrgrorvbrobgbvvoorbggbgrbvgbobovgbgrgbrgborroggorbogogvovgbrbrrroobovorobgorooggbgvorggrbbbboooovrbbrvbggbvrbbvovgobbbvvoovorbrgvrogbovvrbvbgbgvgvgbrobbgooogbrggorbrgbrgobbogvbgbgbbvobbgvbgrorgrogbvorborbrvgvobrbvoovbvvbvvrrgbgrvvbrbbobbvgvoororooooborrbbbgvovogogrgorbobrbggvoorgrovvogrrrbrgbvbrboobvobovvrrvbbvrvovbgrgvvbvvggovrobogvggobbvvbogbbvbvrvvbvvvogbbvorgggbgrrgvrrrbvogrbrbgggobvbgvgbbbbgborooobbrbrvobbbrgboorbrvvobvbrvovovrborvobbborbrobrrbgvvobooogbvbvovrvbvvbrvgvbbobovvvorbrrvvgrobvgbboogrbrbovgrovbrgbbggvgooovbrogogrgbbvogvggobogrgrrvvvbvbvbgobggvbbgrvbvrrorbgvvgogrbovogrorrgvrrvobbgvobbbvovrbbvggrobovvbbrvvgrrbgobbbgrrbgrgobbgrvgoborogvbgvgboogbbvovrgvbrorobbvvbvvoorvbbgvvborb"

// var program = "vrvbvg"
// var program = "roygbvroygbvroygbv"
// var program = "groovyyoyo"

func part1() int {
	current_position := 1
	dist := 0
	for _, r := range program {
		if v, ok := positions[string(r)]; ok {

			relative_position := current_position % 6
			if relative_position == 0 {
				relative_position = 6
			}

			if v > relative_position {
				dist = v - relative_position
			} else {
				dist = (6 - relative_position) + v
			}
			current_position += dist
		}
	}

	return current_position - 1
}

func part2() int {
	var order = "rvbgyo"
	var cycleLength = len(positions)
	total := 0
	prev := 'r' // initial position

	for _, color := range order {
		count := strings.Count(program, string(color))
		if count == 0 {
			continue
		}

		// Get distance between elements considering a cycle
		// Distance (a,b) = b - a
		// + cycle to avoid negative number as (ex. ("v","y"): 3-6 = -3)
		// -1, %cycle and +1 to set result between [1,6] instead of [0,5]
		distance := (positions[string(color)]-positions[string(prev)]+cycleLength-1)%cycleLength + 1

		// First time = distance; each repetition = cycle
		total += distance + (count-1)*cycleLength
		prev = color
	}

	return total
}

func main() {
	fmt.Println("Total distance (part 1):", part1())
	fmt.Println("Total distance (part 1):", part2())
}
