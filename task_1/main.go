package main

import (
	"fmt"
	"os"
	"strconv"
)

func calculate(n, m int) []int {
	path := []int{}
	path = append(path, 1)
	current := 1

	for {
		nextStart := (current-1+m)%n + 1
		if nextStart == 1 {
			break
		}

		path = append(path, nextStart)
		current = nextStart
	}
	return path
}

func main() {
	if len(os.Args) != 5 {
		fmt.Println("go run main.go n1 m1 n2 m2")
		return
	}

	n1, err1 := strconv.Atoi(os.Args[1])
	m1, err2 := strconv.Atoi(os.Args[2])
	n2, err3 := strconv.Atoi(os.Args[3])
	m2, err4 := strconv.Atoi(os.Args[4])

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		fmt.Println("Ошибка. Все аргументы должны быть целыми числами")
		return
	}

	path1 := calculate(n1, m1)
	path2 := calculate(n2, m2)

	for _, val := range path1 {
		fmt.Print(val)
	}
	for _, val := range path2 {
		fmt.Print(val)
	}
	fmt.Println()
}
