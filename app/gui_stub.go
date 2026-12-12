//go:build !windows

package main

import "errors"

func guiRun() error {
	return errors.New("图形界面仅支持 Windows；其他平台可用命令行（help 查看用法）")
}