// Package task は、タスクのタイトルを扱います。
package task

import (
	"strings"
	"unicode/utf8"
)

// maxTitleLength は小文字で始まるので、このパッケージの中だけで使えます。
const maxTitleLength = 20

// NormalizeTitle は前後の空白を取り除いたタイトルを返します。
// 空か長すぎるタイトルなら、ok が false になります。
func NormalizeTitle(s string) (title string, ok bool) {
	title = strings.TrimSpace(s)
	n := utf8.RuneCountInString(title)
	if n == 0 || n > maxTitleLength {
		return "", false
	}
	return title, true
}
