package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func ellipse(filePath string) (x_center, y_center, rx, ry float64, err error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 2 {
			x_center, err = strconv.ParseFloat(parts[0], 64)
			if err != nil {
				return 0, 0, 0, 0, err
			}
			y_center, err = strconv.ParseFloat(parts[1], 64)
			if err != nil {
				return 0, 0, 0, 0, err
			}
		}
	}
	if scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 2 {
			rx, err = strconv.ParseFloat(parts[0], 64)
			if err != nil {
				return 0, 0, 0, 0, err
			}
			ry, err = strconv.ParseFloat(parts[1], 64)
			if err != nil {
				return 0, 0, 0, 0, err
			}
		}
	}

	return x_center, y_center, rx, ry, scanner.Err()
}

func points(filePath string) ([][2]float64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var points [][2]float64
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 2 {
			x, err := strconv.ParseFloat(parts[0], 64)
			if err != nil {
				return nil, err
			}
			y, err := strconv.ParseFloat(parts[1], 64)
			if err != nil {
				return nil, err
			}
			points = append(points, [2]float64{x, y})
		}
	}
	return points, scanner.Err()
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("go run main.go <название_файла_эллипса.txt> <название_файла_точек.txt>")
		os.Exit(1)
	}

	ellipseFile := os.Args[1]
	pointsFile := os.Args[2]

	x_center, y_center, rx, ry, err := ellipse(ellipseFile)
	if err != nil {
		fmt.Printf("Ошибка при чтении файла с данными об эллипсе: %v\n", err)
		os.Exit(1)
	}

	points, err := points(pointsFile)
	if err != nil {
		fmt.Printf("Ошибка при чтении файла с данными о точках: %v\n", err)
		os.Exit(1)
	}

	for _, p := range points {
		x, y := p[0], p[1]
		result := math.Pow(x-x_center, 2)/math.Pow(rx, 2) + math.Pow(y-y_center, 2)/math.Pow(ry, 2)

		if math.Abs(result-1.0) < 1e-9 {
			fmt.Println(0)
		} else if result < 1.0 {
			fmt.Println(1)
		} else {
			fmt.Println(2)
		}
	}
}
