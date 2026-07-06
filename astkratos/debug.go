// Package astkratos debug part: a package-wide switch that turns the debug logging on or off
//
// astkratos 调试部分：一个包级开关，控制调试日志的开与关
package astkratos

// Debug mode switch state
//
// 调试模式开关状态
var debugModeOpen = false

// SetDebugMode enables or disables debug output
//
// SetDebugMode 启用或禁用调试输出
func SetDebugMode(enable bool) {
	debugModeOpen = enable
}

// IsDebugMode returns the current debug mode status
//
// IsDebugMode 返回当前调试模式状态
func IsDebugMode() bool {
	return debugModeOpen
}
