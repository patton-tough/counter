package main

import (
	"fmt"
	"os"
)

func main() {
	println("hello world counter")
	// _表示不需要关注这个变量
	data, _ := os.ReadFile("examples/word.txt")
	wordCount := countWords(data)
	fmt.Println(wordCount)
}

func countWords(data []byte) int {
	wordCount := 0
	for _, x := range data {
		if x == ' ' {
			wordCount += 1
		}
	}
	wordCount++
	return wordCount
}
