// Package utils holds a few text helpers: read a file into trimmed lines, slice a string between bounds
//
// utils 放一些小文本工具：把文件读成去空白的行、按边界截取字符串
package utils

import (
	"bufio"
	"os"
	"strings"

	"github.com/yylego/erero"
	"github.com/yylego/rese"
)

// ReadTrimmedLines reads the file at path and returns its lines, each trimmed of surrounding whitespace
//
// ReadTrimmedLines 读取 path 的文件，返回它的每一行（去掉两侧空白）
func ReadTrimmedLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, erero.Wro(err)
	}
	defer rese.F0(file.Close)

	var lines []string
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		lines = append(lines, strings.TrimSpace(scan.Text()))
	}
	if err := scan.Err(); err != nil {
		return nil, erero.Wro(err)
	}
	return lines, nil
}

// SubstringBetween returns the text between sSub and eSub (bounds excluded); blank when a bound is absent
//
// SubstringBetween 返回 sSub 与 eSub 之间的文本（不含边界）；任一边界缺失时返回空串
func SubstringBetween(s string, sSub, eSub string) string {
	if sIdx, eIdx := strings.Index(s, sSub), strings.LastIndex(s, eSub); sIdx >= 0 && eIdx >= 0 && eIdx >= sIdx+len(sSub) {
		return s[sIdx+len(sSub) : eIdx]
	}
	return "" // Return blank string if no substring is found // 如果没有找到子字符串则返回空字符串
}
