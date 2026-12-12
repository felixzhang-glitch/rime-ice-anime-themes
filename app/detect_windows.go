//go:build windows

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"rimeanime/core"
)

func init() {
	core.Platform.FindWeasel = findWeasel
	core.Platform.Deploy = deployWindows
	core.Platform.ServerRunning = func() bool { return serverProcessPath() != "" }
	core.Platform.StartServer = startServer
}

// serverProcessPath 从运行中的 WeaselServer.exe 拿安装目录（最可靠的探测方式）
func serverProcessPath() string {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return ""
	}
	for {
		name := windows.UTF16PtrToString(&pe.ExeFile[0])
		if strings.EqualFold(name, "WeaselServer.exe") {
			h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pe.ProcessID)
			if err == nil {
				var buf [windows.MAX_PATH]uint16
				size := uint32(len(buf))
				err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size)
				windows.CloseHandle(h)
				if err == nil {
					return windows.UTF16ToString(buf[:size])
				}
			}
		}
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	return ""
}

func parseVer(name string) []int {
	s := strings.TrimPrefix(name, "weasel-")
	parts := strings.Split(s, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			break
		}
		out = append(out, n)
	}
	return out
}

func verGreater(a, b []int) bool {
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func findWeasel() (string, error) {
	if core.WeaselDirOverride != "" {
		dir := core.WeaselDirOverride
		if _, err := os.Stat(filepath.Join(dir, "WeaselDeployer.exe")); err != nil {
			return "", fmt.Errorf("--weasel-dir 无效，缺少 WeaselDeployer.exe: %s", dir)
		}
		return dir, nil
	}
	if p := serverProcessPath(); p != "" {
		return filepath.Dir(p), nil
	}
	var candidates []string
	bases := []string{
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("ProgramFiles"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs"),
	}
	for _, base := range bases {
		if base == "" {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(base, "Rime", "weasel-*"))
		candidates = append(candidates, matches...)
	}
	sort.Strings(candidates)
	best, bestVer := "", []int{}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "WeaselDeployer.exe")); err != nil {
			continue
		}
		v := parseVer(filepath.Base(c))
		if best == "" || verGreater(v, bestVer) {
			best, bestVer = c, v
		}
	}
	if best != "" {
		return best, nil
	}
	return "", errors.New("未找到小狼毫，请先安装（官网 rime.im）或用 --weasel-dir 指定目录")
}

func startServer(dir string) error {
	cmd := exec.Command(filepath.Join(dir, "WeaselServer.exe"))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func deployWindows(dir string, log func(string)) error {
	if log == nil {
		log = func(string) {}
	}
	if serverProcessPath() == "" {
		log("WeaselServer 未运行，尝试启动…")
		if err := startServer(dir); err != nil {
			log("启动失败: " + err.Error())
		} else {
			time.Sleep(1500 * time.Millisecond)
		}
	}
	log("开始部署（首次部署含大词库，可能需要几分钟）…")
	cmd := exec.Command(filepath.Join(dir, "WeaselDeployer.exe"), "/deploy")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if out := strings.TrimSpace(buf.String()); out != "" {
			log(out)
		}
		if err != nil {
			return fmt.Errorf("WeaselDeployer 退出异常: %w", err)
		}
		log("部署完成，主题已生效")
		return nil
	case <-time.After(8 * time.Minute):
		_ = cmd.Process.Kill()
		return errors.New("部署超时（8 分钟），已终止；可稍后手动「重新部署」")
	}
}