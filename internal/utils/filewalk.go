// Package utils file walk part: walk a file tree and run a callback on files that match a suffix
//
// utils 文件遍历部分：遍历目录树，对后缀匹配的文件执行回调
package utils

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/yylego/erero"
)

// SuffixPattern holds a set of file-name suffixes to match against
//
// SuffixPattern 持有一组用于匹配的文件名后缀
type SuffixPattern struct {
	suffixes []string // List of file suffixes used in matching // 用于匹配的文件后缀列表
}

// NewSuffixPattern makes a SuffixPattern from the given suffixes
//
// NewSuffixPattern 用给定后缀创建一个 SuffixPattern
func NewSuffixPattern(suffixes []string) *SuffixPattern {
	return &SuffixPattern{
		suffixes: suffixes,
	}
}

// Match reports if s ends with one of the suffixes
//
// Match 判断 s 是否以其中一个后缀结尾
func (sp *SuffixPattern) Match(s string) bool {
	for _, suffix := range sp.suffixes {
		if strings.HasSuffix(s, suffix) {
			return true
		}
	}
	return false
}

// WalkFiles walks root and runs the callback on each file whose name matches the suffix pattern
//
// WalkFiles 遍历 root，对每个文件名匹配后缀的文件执行回调
func WalkFiles(root string, suffixPattern *SuffixPattern, run func(path string) error) error {
	if err := filepath.WalkDir(root,
		func(path string, item fs.DirEntry, err error) error {
			if err != nil {
				return erero.Wro(err)
			}
			if item == nil || item.IsDir() {
				return nil
			}
			if suffixPattern.Match(path) {
				return run(path)
			}
			return nil
		},
	); err != nil {
		return erero.Wro(err)
	}
	return nil
}
