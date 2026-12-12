package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"rimeanime/core"
)

const usage = `雾凇拼音 · 卡通主题管理器（内置 rime-ice + 哆啦A梦/犬夜叉/柯南/魔豆传奇）

用法:
  RimeAnimeThemes.exe                 打开图形界面
  RimeAnimeThemes.exe install [主题]  安装主题包（自动备份原配置并部署）
  RimeAnimeThemes.exe theme <主题>    切换主题并部署
  RimeAnimeThemes.exe theme list      列出主题
  RimeAnimeThemes.exe deploy          重新部署小狼毫
  RimeAnimeThemes.exe status          查看安装状态
  RimeAnimeThemes.exe backups         列出备份
  RimeAnimeThemes.exe restore [名称]  恢复备份（默认 latest，恢复前会先备份当前状态）
  RimeAnimeThemes.exe version         版本信息

通用参数:
  --user-dir <目录>    覆盖 Rime 用户目录（默认 %APPDATA%\Rime）
  --weasel-dir <目录>  覆盖小狼毫安装目录（默认自动探测）
  --no-deploy          只改文件，不触发部署
  --no-backup          安装时跳过备份（不建议）

主题可用 id / 短名 / 中文名: anime_doraemon | doraemon | 哆啦A梦 …
`

func cliLog(msg string) {
	fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05"), msg)
}

// splitArgs 把 flag 与位置参数分开（Go flag 包遇到位置参数即停止解析）
func splitArgs(args []string) (flags, pos []string) {
	valueFlags := map[string]bool{
		"--user-dir": true, "-user-dir": true,
		"--weasel-dir": true, "-weasel-dir": true,
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return
}

func first(pos []string) string {
	if len(pos) == 0 {
		return ""
	}
	return pos[0]
}

func runCLI(args []string) int {
	cmd := args[0]
	if cmd == "help" || cmd == "-h" || cmd == "--help" {
		fmt.Print(usage)
		return 0
	}

	flags, pos := splitArgs(args[1:])
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	userDirFlag := fs.String("user-dir", "", "Rime 用户目录")
	weaselDirFlag := fs.String("weasel-dir", "", "小狼毫安装目录")
	noDeploy := fs.Bool("no-deploy", false, "不触发部署")
	noBackup := fs.Bool("no-backup", false, "跳过备份")
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	if *weaselDirFlag != "" {
		core.WeaselDirOverride = *weaselDirFlag
	}
	if cmd == "version" {
		v, err := core.LoadVersion()
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			return 1
		}
		fmt.Printf("rime-ice-anime-themes v%s\nrime-ice: %s (%s)\n构建时间: %s\n",
			v.AppVersion, v.RimeIceCommit[:12], v.RimeIceDate, v.BuiltAt)
		return 0
	}
	if cmd == "theme" && first(pos) == "list" {
		meta, err := core.LoadMeta()
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			return 1
		}
		for _, t := range meta.Themes {
			fmt.Printf("%-18s %-6s %-10s %s\n", t.ID, t.Name, t.En, t.Desc)
		}
		return 0
	}
	userDir, err := core.ResolveUserDir(*userDirFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		return 1
	}

	switch cmd {
	case "install":
		err = core.Install(core.InstallOptions{
			UserDir: userDir, ThemeID: first(pos),
			NoBackup: *noBackup, NoDeploy: *noDeploy, Log: cliLog,
		})
	case "theme":
		key := first(pos)
		if key == "" {
			fmt.Fprintln(os.Stderr, "用法: theme <主题> | theme list")
			return 2
		}
		err = core.SwitchTheme(userDir, key, *noDeploy, cliLog)
	case "deploy":
		err = core.Deploy(cliLog)
	case "status":
		s, err := core.Status(userDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			return 1
		}
		installed := "未安装"
		if s.Installed {
			installed = "已安装 v" + s.AppVersion
		}
		rimeIce := "缺失"
		if s.RimeIce {
			rimeIce = "已就位"
		}
		weasel := s.WeaselDir
		if weasel == "" {
			weasel = "未检测到（" + s.WeaselErr + "）"
		}
		server := "未运行"
		if s.ServerRunning {
			server = "运行中"
		}
		fmt.Printf("用户目录:   %s\n主题包:     %s\n当前主题:   %s\n雾凇拼音:   %s\n小狼毫:     %s\n服务进程:   %s\n备份数量:   %d\n",
			s.UserDir, installed, s.CurrentTheme, rimeIce, weasel, server, s.BackupCount)
		return 0
	case "backups":
		bs, err := core.ListBackups(userDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			return 1
		}
		if len(bs) == 0 {
			fmt.Println("（无备份）")
			return 0
		}
		for _, b := range bs {
			fmt.Printf("%s  %s\n", b.Name, b.ModTime.Format("2006-01-02 15:04:05"))
		}
		return 0
	case "restore":
		err = core.RestoreBackup(userDir, first(pos), *noDeploy, cliLog)
	default:
		fmt.Fprintf(os.Stderr, "未知命令 %q\n\n%s", cmd, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		if strings.Contains(err.Error(), "仅支持 Windows") {
			fmt.Fprintln(os.Stderr, "提示: 安装/切换的文件操作可加 --no-deploy 在其他平台执行")
		}
		return 1
	}
	return 0
}