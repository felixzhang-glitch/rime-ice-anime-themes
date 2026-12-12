package core

import "errors"

// PlatformHooks 由 detect_windows.go 在 init 中注入 Windows 实现
type PlatformHooks struct {
	FindWeasel    func() (string, error)
	Deploy        func(dir string, log func(string)) error
	ServerRunning func() bool
	StartServer   func(dir string) error
}

var errOnlyWindows = errors.New("该操作仅支持 Windows（小狼毫）")

var Platform = PlatformHooks{
	FindWeasel:    func() (string, error) { return "", errOnlyWindows },
	Deploy:        func(string, func(string)) error { return errOnlyWindows },
	ServerRunning: func() bool { return false },
	StartServer:   func(string) error { return errOnlyWindows },
}