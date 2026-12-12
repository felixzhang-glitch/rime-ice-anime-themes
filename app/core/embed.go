package core

import "embed"

// Embedded 内嵌 rime-ice（gzip）与主题资产，单文件 exe 离线安装
// all: 前缀确保 . 与 _ 开头的文件也被包含
//
//go:embed all:embedded
var Embedded embed.FS