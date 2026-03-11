package utils_test

import (
	"testing"

	"github.com/yylego/kratos-ast/internal/utils"
	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"github.com/yylego/runpath"
)

// TestGetTrimmedLines tests file reading with line trimming
//
// TestGetTrimmedLines 测试带行修剪的文件读取
func TestGetTrimmedLines(t *testing.T) {
	data := rese.A1(utils.GetTrimmedLines(runpath.Path()))
	t.Log(neatjsons.S(data))
}

// TestGetSubstringBetween tests substring extraction between bounds
//
// TestGetSubstringBetween 测试分隔符之间的子字符串提取
func TestGetSubstringBetween(t *testing.T) {
	res := utils.GetSubstringBetween("abc", "a", "c")
	require.Equal(t, "b", res)
}
