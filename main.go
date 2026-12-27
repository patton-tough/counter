package main

import "os"

func main() {
	println("hello world counter")
	// _表示不需要关注这个变量
	data, _ := os.ReadFile("examples/word.txt")
	println("data:", string(data))
}
