package utils

import (
	"encoding/json"
	"fmt"
	"strings"
)

func Decode1(text string, resp interface{}) (err error) {
	fmt.Sprintf("--------------大模型返回的结果：--------------------")
	fmt.Println(text)
	// 检查响应是否以指定格式开始和结束
	if strings.HasPrefix(text, "```json") {
		// 去掉开头的 ```json 和结尾的 ```
		text = text[8:] // 切掉开头的 ```json

	}
	if strings.HasSuffix(text, "```") {
		text = strings.TrimSuffix(text, "```") // 切掉结尾的 ```

	}
	text = strings.TrimSpace(text) // 返回去除多余空白的结果
	return json.Unmarshal([]byte(text), &resp)
}
