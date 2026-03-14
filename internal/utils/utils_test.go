package utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/kratos-ast/internal/utils"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"github.com/yylego/runpath"
)

// TestReadTrimmedLines tests file reading with line trimming
//
// TestReadTrimmedLines 测试带行修剪的文件读取
func TestReadTrimmedLines(t *testing.T) {
	data := rese.A1(utils.ReadTrimmedLines(runpath.Path()))
	t.Log(neatjsons.S(data))
}

// TestSubstringBetween tests substring extraction between bounds
//
// TestSubstringBetween 测试分隔符之间的子字符串提取
func TestSubstringBetween(t *testing.T) {
	res := utils.SubstringBetween("abc", "a", "c")
	require.Equal(t, "b", res)
}
