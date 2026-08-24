// Package slug 提供中文友好的 URL 别名生成。
package slug

import (
	"strings"
	"unicode"
)

// Slugify 将标题转换为 URL 友好的别名。
// 保留中文字符、字母与数字，其余字符折叠为连字符。
func Slugify(title string) string {
	title = strings.TrimSpace(title)
	var b strings.Builder
	lastHyphen := false
	for _, r := range title {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
			lastHyphen = false
		default:
			// 标点、空白与特殊符号统一折叠为连字符
			if !lastHyphen && b.Len() > 0 {
				b.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "untitled"
	}
	return out
}
