package main

import "testing"

func TestCountWords(t *testing.T) {
	// 输入和输出
	input := "one two three four five"
	wants := 5

	res := countWords([]byte(input))

	if res != wants {
		// 标记失败且执行
		t.Fail()
	}
}
