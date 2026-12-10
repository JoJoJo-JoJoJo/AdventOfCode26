package main

import (
	"fmt"
	"math/rand"
)

// todo: Do a deep dive into slices in Go
func GenSymbolArr(symbolsMap map[string]uint) []string {
	symbolArr := []string{}

	for symbol, count := range symbolsMap {
		for range count {
			symbolArr = append(symbolArr, symbol)
		}
	}

	return symbolArr
}

func getRandNum(min int, max int) int {
	randNum := rand.Intn(max-min+1) + min
	return randNum
}

func GetSpin(reel []string, rows int, cols int) [][]string {
	result := [][]string{}

	for range rows {
		result = append(result, []string{})
	}

	for range cols {
		selected := map[int]bool{}

		for row := range rows {
			for true {
				randIndex := getRandNum(0, len(reel)-1)
				_, exists := selected[randIndex]

				if !exists {
					selected[randIndex] = true
					result[row] = append(result[row], reel[randIndex])
					break
				}
			}
		}
	}
	return result
}

func PrintSpin(spin [][]string) {
	for _, row := range spin {
		for j, symbol := range row {
			fmt.Print(symbol)
			if j != len(row)-1 {
				fmt.Print(" | ")
			}
		}
		fmt.Println()
	}
}
