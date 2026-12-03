package main

import (
	"bufio"
	"fmt"
	"os"
)

func solve(file *os.File) {

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	if scanner.Err() != nil {
		panic(scanner.Err())
	}
	locate := scanner.Bytes()

	col := []byte{}
	genCols(&col, len(locate))

	ans := 0

	l := 0
	r := 1

	fmt.Println(string(locate))
	// Genuinely atrocious solution
	for i := 0; i < len(locate); i++ {
		if col[r] == locate[i] {
			fmt.Println(string(locate[i]), i, l, r)
			ans += r - l
			l = r
		} else {
			i--
		}
		r++
	}
	fmt.Println(len(col), ans)
}

func genCols(cols *[]byte, l int) {
	colors := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	for range l {
		*cols = append(*(cols), colors...)
	}
}

func main() {
	f, _ := os.Open("./input.txt")
	solve(f)
}
