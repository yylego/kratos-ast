package astkratos_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/kratos-ast/astkratos"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/runpath"
)

// TestGetModuleInfo tests module information extraction from go.mod
//
// TestGetModuleInfo 测试从 go.mod 提取模块信息
func TestGetModuleInfo(t *testing.T) {
	moduleInfo, err := astkratos.GetModuleInfo(runpath.PARENT.Path())
	require.NoError(t, err)
	t.Log(neatjsons.S(moduleInfo))
	require.Equal(t, "go1.25.0", moduleInfo.GetToolchainVersion())
}
