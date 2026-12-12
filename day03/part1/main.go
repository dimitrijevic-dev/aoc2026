package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	raw, _ := os.ReadFile("day03/part1/input.txt")
	split := strings.Split(string(raw), "\r\n")
	s, x, y := 0, 0, 0

	for y <= len(split)-1 {
		for x <= len(split[0])-1 {
			if split[y][x] == '#' {
				d := 1
				for y+d <= len(split)-1 && x+d <= len(split[0])-1 {
					if split[y+d][x] == '#' && split[y][x+d] == '#' && split[y+d][x+d] == '#' {
						s++
					}
					d++
				}
			}
			x++
		}
		y++
		x = 0
	}
	fmt.Println(s)
}
