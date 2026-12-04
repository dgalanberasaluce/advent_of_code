package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid [][]rune
		want int
	}{
		{"", [][]rune{
			[]rune("#...#"),
			[]rune("....."),
			[]rune("....."),
			[]rune("....."),
			[]rune("#...#"),
		}, 1},
		{"", [][]rune{
			[]rune(".#..#"),
			[]rune("....."),
			[]rune("....."),
			[]rune(".#..#"),
			[]rune("....."),
		}, 1},
		{"", [][]rune{
			[]rune("#..#"),
			[]rune(".##."),
			[]rune(".##."),
			[]rune("#..#"),
		}, 2},
		{"", [][]rune{
			[]rune("#.#.#"),
			[]rune("....."),
			[]rune("#.#.#"),
			[]rune("....."),
			[]rune("#.#.#"),
		}, 5},
		{"", [][]rune{
			[]rune("#####"),
			[]rune("#####"),
			[]rune("#####"),
			[]rune("#####"),
			[]rune("#####"),
		}, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.grid); got != tt.want {
				t.Errorf("part1(%q) = %d; expected %d", tt.grid, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name string
		grid [][]rune
		want int
	}{
		{"", [][]rune{
			[]rune("#...#"),
			[]rune("....."),
			[]rune("....."),
			[]rune("....."),
			[]rune("#...#"),
		}, 1},
		{"", [][]rune{
			[]rune(".#..."),
			[]rune("....#"),
			[]rune("....."),
			[]rune("#...."),
			[]rune("...#."),
		}, 1},
		{"", [][]rune{
			[]rune("..#.."),
			[]rune("....."),
			[]rune("#...#"),
			[]rune("....."),
			[]rune("..#.."),
		}, 1},
		{"", [][]rune{
			[]rune("#..#..#"),
			[]rune("......."),
			[]rune("......."),
			[]rune("#..#..#"),
			[]rune("......."),
			[]rune("......."),
			[]rune("#..#..#"),
		}, 6},
		{"", [][]rune{
			[]rune("..#...."),
			[]rune("....#.."),
			[]rune(".#....#"),
			[]rune("...#..."),
			[]rune("#....#."),
			[]rune("..#...."),
			[]rune("....#.."),
		}, 6},
		{"", [][]rune{
			[]rune("#######"),
			[]rune("#######"),
			[]rune("#######"),
			[]rune("#######"),
			[]rune("#######"),
			[]rune("#######"),
			[]rune("#######"),
		}, 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.grid); got != tt.want {
				t.Errorf("part2(%q) = %d; expected %d", tt.grid, got, tt.want)
			}
		})
	}
}
