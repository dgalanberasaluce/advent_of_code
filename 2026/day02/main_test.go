package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    int
	}{
		{"First", "obbvb", 16},
		{"Second", "roygbv", 11},
		{"Fourth", "vbgyor", 30},
		{"Third", "vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.program); got != tt.want {
				t.Errorf("part1(%q) = %d; expected %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    int
	}{
		{"First", "rybryb", 32},
		{"Second", "vrvbvg", 33},
		{"Fourth", "groovyyoyo", 55},
		{"Third", "roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.program); got != tt.want {
				t.Errorf("part2(%q) = %d; expected %d", tt.program, got, tt.want)
			}
		})
	}
}
