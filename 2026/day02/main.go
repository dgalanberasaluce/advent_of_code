package main

import (
	"fmt"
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

func part1() {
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
			// fmt.Println("Pos actual: ", current_position, "char:", string(r), "dist", dist)
		}
	}
	fmt.Println("Total distance:", current_position-1)

}

func main() {
	counter := make(map[string]int)
	for _, w := range program {
		counter[string(w)]++
	}

	acc := 0
	prev := "r"

	for _, elem := range "rvbgyo" {
		if count, ok := counter[string(elem)]; ok {
			fmt.Println("Repeticiones de ", string(elem), count)
			if prev == string(elem) { // Caso inicial "r"
				acc += count * 6
			} else {
				if prev == "r" {
					acc += (count-1)*6 + positions[string(elem)] - positions["r"]
				} else {
					acc += (count-1)*6 + 6 - (positions[string(prev)] - positions[string(elem)])
				}
			}
			prev = string(elem)
			fmt.Println(acc, string(elem))
		}
	}

	fmt.Println(acc)
}
