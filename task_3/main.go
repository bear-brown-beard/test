package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

const maxMoves = 20 //максимальное количество ходов

func readNumbers(filePath string) ([]int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var nums []int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		nums = append(nums, num)
	}
	return nums, scanner.Err()
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func processingFile(filePath string) {
	nums, err := readNumbers(filePath)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}

	if len(nums) == 0 {
		fmt.Println("Пустой файл")
		return
	}

	sort.Ints(nums)
	median := nums[len(nums)/2]

	totalMoves := 0
	for _, num := range nums {
		totalMoves += abs(num - median)
	}

	if totalMoves > maxMoves {
		fmt.Println("20 ходов недостаточно для приведения всех элементов массива к одному числу")
	} else {
		fmt.Println(totalMoves)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("go run main.go <название_файла1.txt> <название_файла2.txt>") //эта команда вводится в терминале
		os.Exit(1)
	}

	for _, filePath := range os.Args[1:] {
		processingFile(filePath)
	}
}
