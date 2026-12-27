package main

import (
	"fmt"
	"os"
)

func main() {
	println("hello world counter")
	// _表示不需要关注这个变量
	data, _ := os.ReadFile("examples/word.txt")
	wordCount := CountWords(data)
	fmt.Println(wordCount)
}

func CountWords(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	wordCount := 0
	for _, x := range data {
		if x == ' ' {
			wordCount += 1
		}
	}
	wordCount++
	return wordCount
}
