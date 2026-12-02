package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type id struct {
	count int
	id    string
}

func ans(input *os.File) {
	scanner := bufio.NewScanner(input)

	freq := make(map[string]*id)

	for scanner.Scan() {
		t := scanner.Text()

		if t == "" {
			break
		}

		if _, ok := freq[t]; !ok {
			freq[t] = &id{
				count: 1,
				id:    t,
			}
		} else {
			freq[t].count++
		}
	}

	var freqArr []id
	for _, v := range freq {
		freqArr = append(freqArr, *v)
	}

	sort.Slice(freqArr, func(i, j int) bool {
		return freqArr[i].count > freqArr[j].count
	})

	// -- Part 1 --
	ans := 1

	for i := 0; i < 3; i++ {
		num, _ := strconv.Atoi(freqArr[i].id)
		ans *= num
	}

	fmt.Println("PART 1  > ", ans)

	// -- Part 2 --
	ans = 1

	for i := len(freqArr) - 1; i > len(freqArr)-4; i-- {
		num, _ := strconv.Atoi(freqArr[i].id)
		ans *= num
	}

	fmt.Println("PART 2  > ", ans)

}

func main() {
	input, _ := os.Open("./input.txt")

	ans(input)
}
