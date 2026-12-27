package main

import "testing"

func TestCountWords(t *testing.T) {
	// 输入和输出
	input := "one two three four five"
	wants := 5

	res := CountWords([]byte(input))

	if res != wants {
		t.Logf("excepted: %d got: %d", wants, res)
		t.Log("excepted", wants, "result", res)
		// 标记失败且执行
		t.Fail()
	}
	input = ""
	wants = 0
	res = CountWords([]byte(input))
	if res != wants {
		t.Log("excepted", wants, "result", res)
		t.Fail()
	}
	input = " "
	wants = 0
	res = CountWords([]byte(input))
	if res != wants {
		t.Log("excepted", wants, "result", res)
		t.Fail()
	}
}
