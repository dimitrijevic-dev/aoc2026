package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {

	raw, _ := os.ReadFile("day01/input.txt")

	m := make(map[int]int)
	for x := range strings.SplitSeq(string(raw), "\r\n") {
		n, _ := strconv.Atoi(string(x))
		m[n]++
	}

	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}

	sort.Slice(ids, func(i, j int) bool { return m[ids[i]] > m[ids[j]] })

	res := ids[0] * ids[1] * ids[2]
	fmt.Println(res)
}
