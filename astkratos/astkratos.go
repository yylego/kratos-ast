// Package astkratos reads a Kratos project via Go AST to find its gRPC clients, servers, services, and structs
//
// astkratos 用 Go AST 读取 Kratos 项目，找出其 gRPC 客户端、服务端、服务和结构体
package astkratos

import (
	"go/ast"
	"os"
	"path/filepath"
	"strings"

	"github.com/yylego/kratos-ast/internal/utils"
	"github.com/yylego/must"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/rese"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/syntaxgo/syntaxgo_astnode"
	"github.com/yylego/syntaxgo/syntaxgo_search"
	"github.com/yylego/zaplog"
)

// GrpcDefinition represents a gRPC type definition with its name and package
//
// GrpcDefinition 表示 gRPC 类型定义，包含名称和包信息
type GrpcDefinition struct {
	Name    string // Name of the gRPC type // gRPC 类型名称
	Package string // Package name where the type is defined // 类型定义所在的包名
	SrcPath string // Source file path where the type is defined // 类型定义所在的源文件路径
}

// grpcTypeMatch decides if a type declaration is a wanted gRPC definition; when so it gives back the name to record
//
// grpcTypeMatch 判断一个类型声明是不是想要的 gRPC 定义；若是则返回要记录的名称
type grpcTypeMatch func(name string, typeSpec *ast.TypeSpec) (matchedName string, matched bool)

// listGrpcDefinitions walks each _grpc.pb.go within root, parses it as AST, and collects the type declarations the match accepts
// Reading the AST keeps the scan stable across gofmt / protoc format changes, unlike line-string matching
//
// listGrpcDefinitions 遍历 root 下每个 _grpc.pb.go，按 AST 解析，收集 match 认可的类型声明
// 走 AST 让扫描不受 gofmt / protoc 格式变化影响，比逐行字符串匹配稳健
func listGrpcDefinitions(root string, match grpcTypeMatch) (definitions []*GrpcDefinition) {
	definitions = make([]*GrpcDefinition, 0)

	must.Done(utils.WalkFiles(root, utils.NewSuffixPattern([]string{"_grpc.pb.go"}), func(path string) error {
		if debugModeOpen {
			zaplog.SUG.Debugln("examining generated protobuf source:", path)
		}
		// Parse the source into an AST, then keep declaration sequence via FindTypes
		// 把源码解析成 AST，再用 FindTypes 保持声明顺序
		fileSource := rese.V1(os.ReadFile(path))
		astBundle := rese.P1(syntaxgo_ast.NewAstBundleV1(fileSource))
		astFile, _ := astBundle.GetBundle()
		pkgName := astFile.Name.Name
		for _, typeSpec := range syntaxgo_search.FindTypes(astFile) {
			if matchedName, ok := match(typeSpec.Name.Name, typeSpec); ok {
				definitions = append(definitions, &GrpcDefinition{
					Name:    matchedName,
					Package: pkgName,
					SrcPath: rese.V1(filepath.Abs(path)),
				})
			}
		}
		return nil
	}))
	return definitions
}

// ListGrpcClients lists gRPC client types in the specified root path
//
// ListGrpcClients 列出指定根目录下的 gRPC 客户端类型
func ListGrpcClients(root string) (definitions []*GrpcDefinition) {
	return listGrpcDefinitions(root, func(name string, typeSpec *ast.TypeSpec) (string, bool) {
		if _, isInterface := typeSpec.Type.(*ast.InterfaceType); isInterface && strings.HasSuffix(name, "Client") {
			return name, true
		}
		return "", false
	})
}

// ListGrpcServers lists gRPC server types in the specified root path
// Skips the UnsafeXxxServer guard interface, matching what the old code did
//
// ListGrpcServers 列出指定根目录下的 gRPC 服务器类型
// 跳过 UnsafeXxxServer 守卫接口，与原行为一致
func ListGrpcServers(root string) (definitions []*GrpcDefinition) {
	return listGrpcDefinitions(root, func(name string, typeSpec *ast.TypeSpec) (string, bool) {
		if _, isInterface := typeSpec.Type.(*ast.InterfaceType); isInterface && strings.HasSuffix(name, "Server") && !strings.HasPrefix(name, "Unsafe") {
			return name, true
		}
		return "", false
	})
}

// listUnimplementedServers lists unimplemented gRPC server types in the specified root path
// The AST match ignores the struct{} vs struct { } spacing that the old line-string version had to split in two
//
// listUnimplementedServers 列出指定根目录下的未实现 gRPC 服务器类型
// AST 匹配无视 struct{} 与 struct { } 的空格差异，旧的逐行字符串版为此专门分了两种情况
func listUnimplementedServers(root string) (definitions []*GrpcDefinition) {
	return listGrpcDefinitions(root, func(name string, typeSpec *ast.TypeSpec) (string, bool) {
		if _, isStruct := typeSpec.Type.(*ast.StructType); isStruct && strings.HasPrefix(name, "Unimplemented") && strings.HasSuffix(name, "Server") {
			return name, true
		}
		return "", false
	})
}

// ListGrpcServices lists gRPC services in the specified root path
//
// ListGrpcServices 列出指定根目录下的 gRPC 服务
func ListGrpcServices(root string) (definitions []*GrpcDefinition) {
	if debugModeOpen {
		zaplog.SUG.Debugln("resolving service definitions in project:", root)
	}

	definitions = make([]*GrpcDefinition, 0)
	// Iterate through unimplemented gRPC servers and extract service names
	// 遍历未实现的 gRPC 服务器并提取服务名称
	for _, item := range listUnimplementedServers(root) {
		if debugModeOpen {
			zaplog.SUG.Debugln("identified service:", item.Name, "within package:", item.Package)
		}
		serviceName := utils.SubstringBetween(item.Name, "Unimplemented", "Server")
		must.OK(serviceName)
		// Append the gRPC service definition to the list
		// 将 gRPC 服务定义添加到列表中
		definitions = append(definitions, &GrpcDefinition{
			Name:    serviceName,
			Package: item.Package,
			SrcPath: item.SrcPath,
		})
	}

	if debugModeOpen {
		zaplog.SUG.Debugln("resolved service definitions:", neatjsons.S(definitions))
	}
	return definitions
}

// StructDefinition represents a struct definition with its name, type, source code, and code snippet
//
// StructDefinition 表示结构体定义，包含名称、类型、源码和代码片段
type StructDefinition struct {
	Name       string          // Struct name // 结构体名称
	Type       *ast.StructType // AST representation of the struct // 结构体的 AST 表示
	FileSource []byte          // The entire source code of the source file // 源文件的完整源码
	Code       string          // The code snippet defining the struct // 定义结构体的代码片段
}

// ParseStructs gets struct definitions in the specified file and returns them as a map
//
// ParseStructs 获取指定文件中的结构体定义并返回映射表
func ParseStructs(path string) map[string]*StructDefinition {
	if debugModeOpen {
		zaplog.SUG.Debugln("parsing Go struct definitions from:", path)
	}

	structs := map[string]*StructDefinition{}

	// Read the entire source code of the file
	// 读取文件的完整源代码
	fileSource := rese.V1(os.ReadFile(path))
	// Parse the source code into an AST bundle
	// 将源代码解析为 AST 包
	astBundle := rese.P1(syntaxgo_ast.NewAstBundleV1(fileSource))
	astFile, _ := astBundle.GetBundle()

	// Map struct types based on name
	// 按名称映射结构体类型
	structTypes := syntaxgo_search.MapStructTypesByName(astFile)
	for structName, structType := range structTypes {
		// Get the code snippet defining the struct
		// 获取定义结构体的代码片段
		code := syntaxgo_astnode.GetText(fileSource, structType)
		if debugModeOpen {
			zaplog.SUG.Debugln("extracted struct:", structName, "with source:", code)
		}
		// Add the struct definition to the map
		// 将结构体定义添加到映射表中
		structs[structName] = &StructDefinition{
			Name:       structName,
			Type:       structType,
			FileSource: fileSource,
			Code:       code,
		}
	}

	if debugModeOpen {
		zaplog.SUG.Debugln("struct parsing completed, discovered", len(structs), "definitions")
	}
	return structs
}

// HasGrpcClients checks if gRPC clients exist in the specified root path
// Returns true when at least one gRPC client is found
//
// HasGrpcClients 检查指定根目录下是否存在 gRPC 客户端
// 找到至少一个 gRPC 客户端时返回 true
func HasGrpcClients(root string) bool {
	return len(ListGrpcClients(root)) > 0
}

// HasGrpcServers checks if gRPC services exist in the specified root path
// Returns true when at least one gRPC service is found
//
// HasGrpcServers 检查指定根目录下是否存在 gRPC 服务器
// 找到至少一个 gRPC 服务器时返回 true
func HasGrpcServers(root string) bool {
	return len(ListGrpcServers(root)) > 0
}

// CountGrpcServices returns the count of gRPC services in the specified root path
// Provides quick statistics without returning the complete service list
//
// CountGrpcServices 返回指定根目录下 gRPC 服务的总数
// 提供快速统计信息而无需返回完整的服务列表
func CountGrpcServices(root string) int {
	return len(ListGrpcServices(root))
}

// ProjectReport gathers a project's module info plus its gRPC clients, servers, and services
//
// ProjectReport 汇总一个项目的模块信息以及它的 gRPC 客户端、服务端、服务
type ProjectReport struct {
	ModuleInfo *ModuleInfo       `json:"moduleInfo"` // The project's module info // 项目的模块信息
	Clients    []*GrpcDefinition `json:"clients"`    // List of gRPC clients // gRPC 客户端列表
	Servers    []*GrpcDefinition `json:"servers"`    // List of gRPC servers // gRPC 服务器列表
	Services   []*GrpcDefinition `json:"services"`   // List of gRPC services // gRPC 服务列表
}

// AnalyzeProject reads the module info plus the gRPC clients / servers / services in the project's api path
//
// AnalyzeProject 读取模块信息，以及项目 api 目录下的 gRPC 客户端 / 服务端 / 服务
func AnalyzeProject(projectRoot string) *ProjectReport {
	// Get module information first
	// 首先获取模块信息
	moduleInfo := rese.P1(GetModuleInfo(projectRoot))

	// Analyze gRPC components in API path
	// 分析 API 目录中的 gRPC 组件
	apiPath := osmustexist.ROOT(filepath.Join(projectRoot, "api"))

	// Build the report
	// 构建报告
	return &ProjectReport{
		ModuleInfo: moduleInfo,
		Clients:    ListGrpcClients(apiPath),
		Servers:    ListGrpcServers(apiPath),
		Services:   ListGrpcServices(apiPath),
	}
}
