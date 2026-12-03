package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type WordCount struct {
	Word  string
	Count int
}

func compare(a, b WordCount) int {
	return cmp.Or(
		cmp.Compare(b.Count, a.Count),
		cmp.Compare(a.Word, b.Word),
	)
}

func compareAsc(a, b WordCount) int {
	return cmp.Or(
		cmp.Compare(a.Count, b.Count),
		cmp.Compare(a.Word, b.Word),
	)
}

func topk(words []string, k int) []WordCount {
	counter := make(map[string]int)
	for _, w := range words {
		counter[w]++
	}

	top := make([]WordCount, 0, k+1)
	for w, n := range counter {
		f := WordCount{w, n}
		i, _ := slices.BinarySearchFunc(top, f, compare)
		if i < k {
			top = slices.Insert(top, i, f)
			top = top[:min(len(top), k)]
		}
	}
	return top
}

func bottomk(words []string, k int) []WordCount {
	counter := make(map[string]int)
	for _, w := range words {
		counter[w]++
	}

	bottom := make([]WordCount, 0, k+1)
	for w, n := range counter {
		wc := WordCount{w, n}
		i, _ := slices.BinarySearchFunc(bottom, wc, compareAsc)
		if i < k {
			bottom = slices.Insert(bottom, i, wc)
			bottom = bottom[:min(len(bottom), k)]
		}
	}
	return bottom
}

func part1(words []string) {
	top3 := topk(words, 3)
	product := 1

	for i := range len(top3) {
		fmt.Println(top3[i].Word, top3[i].Count)
		num, err := strconv.Atoi(top3[i].Word)
		if err != nil {
			log.Fatal(err)
		}
		product *= num
	}
	fmt.Println(product)

}

func part2(words []string) {
	bottom3 := bottomk(words, 3)
	product := 1

	for i := range bottom3 {
		fmt.Println(bottom3[i].Word, bottom3[i].Count)
		num, err := strconv.Atoi(bottom3[i].Word)
		if err != nil {
			log.Fatal(err)
		}
		product *= num
	}
	fmt.Println(product)
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	var words []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if w := strings.TrimSpace(sc.Text()); w != "" {
			words = append(words, w)
		}
	}

	part1(words)
	part2(words)
}
