package main

import (
	"fmt"
	"os"
)

func main() {

	raw, _ := os.ReadFile("day02/input.txt")
	m := []rune("roygbv")
	d := 0
	l := 0

	for _, x := range string(raw) {
		if m[l] == x {
			if l >= len(m)-1 {
				l = 0
			} else {
				l++
			}
			d++
		}
		for m[l] != x {
			if l >= len(m)-1 {
				l = 0
			} else {
				l++
			}
			d++
		}
	}
	fmt.Println(d)
}
