// Package astkratos module part: read a project's go.mod as JSON via `go mod edit -json`
//
// astkratos 模块部分：用 `go mod edit -json` 把项目的 go.mod 读成 JSON
package astkratos

import (
	"encoding/json"

	"github.com/yylego/must"
	"github.com/yylego/osexec"
	"github.com/yylego/rese"
	"github.com/yylego/tern/zerotern"
)

// Module represents the core module information from go.mod
// Contains basic module path and identification data
//
// Module 代表来自 go.mod 的核心模块信息
// 包含基本的模块路径和识别数据
type Module struct {
	Path string `json:"Path"` // Module path name // 模块路径名称
}

// Require is one go.mod require line: path, version, and indirect flag
//
// Require 对应 go.mod 里的一条 require：路径、版本、是否间接
type Require struct {
	Path     string `json:"Path"`     // Required module path // 依赖模块路径
	Version  string `json:"Version"`  // Required version // 所需版本
	Indirect bool   `json:"Indirect"` // If this is an indirect import // 是否为间接依赖
}

// ModuleInfo mirrors the JSON that `go mod edit -json` prints: module, Go version, toolchain, requires
//
// ModuleInfo 对应 `go mod edit -json` 输出的 JSON：模块、Go 版本、工具链、依赖
type ModuleInfo struct {
	Module    *Module    `json:"Module"`    // Core module information // 核心模块信息
	Go        string     `json:"Go"`        // Go version requirement // Go 版本要求
	Toolchain string     `json:"Toolchain"` // Toolchain version if specified // 指定的工具链版本
	Require   []*Require `json:"Require"`   // Module dependencies list // 模块依赖列表
}

// GetToolchainVersion returns the toolchain version, falling back to "go" + the module Go version
//
// GetToolchainVersion 返回工具链版本；没有时回退到 "go" + 模块的 Go 版本
func (a *ModuleInfo) GetToolchainVersion() string {
	return zerotern.VF(a.Toolchain, func() string {
		return "go" + a.Go // Add go prefix to keep version consistent // 添加 go 前缀保持版本一致性
	})
}

// GetModuleInfo runs `go mod edit -json` in projectPath and unmarshals the result into ModuleInfo
//
// GetModuleInfo 在 projectPath 跑 `go mod edit -json`，把结果反序列化成 ModuleInfo
func GetModuleInfo(projectPath string) (*ModuleInfo, error) {
	output := rese.V1(osexec.ExecInPath(projectPath, "go", "mod", "edit", "-json"))
	var moduleInfo ModuleInfo
	must.Done(json.Unmarshal(output, &moduleInfo))
	return &moduleInfo, nil
}
