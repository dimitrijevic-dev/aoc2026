package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	raw, _ := os.ReadFile("day03/part2/input.txt")
	text := strings.ReplaceAll(strings.TrimSpace(string(raw)), "\r\n", "\n")
	grid := strings.Split(text, "\n")
	h, w := len(grid), len(grid[0])

	isTree := func(x, y int) bool {
		return y >= 0 && y < h && x >= 0 && x < w && grid[y][x] == '#'
	}

	s := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if !isTree(x, y) {
				continue
			}
			for dx := 1; dx < w; dx++ {
				for dy := 0; dy < h; dy++ {
					if isTree(x+dx, y+dy) &&
						isTree(x+dx-dy, y+dy+dx) &&
						isTree(x-dy, y+dx) {
						s++
					}
				}
			}
		}
	}
	fmt.Println(s)
}
