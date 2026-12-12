package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		os.Exit(runCLI(os.Args[1:]))
	}
	if err := guiRun(); err != nil {
		fmt.Fprintln(os.Stderr, "GUI 启动失败:", err)
		os.Exit(1)
	}
}