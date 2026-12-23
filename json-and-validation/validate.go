package main

import (
	"strings"
	"unicode/utf8"
)

// maxTitleRunes は、タイトルの文字数の上限です。
const maxTitleRunes = 100

// checkTitle は、前後の空白を除いたタイトルと、問題があればその説明を返します。
func checkTitle(title string) (string, string) {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return "", "required"
	case utf8.RuneCountInString(title) > maxTitleRunes:
		return "", "must be 100 characters or less"
	}
	return title, ""
}
