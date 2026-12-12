//go:build windows

package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxn/walk"

	"rimeanime/core"
)

type themeCard struct {
	theme   core.Theme
	comp    *walk.Composite
	iv      *walk.ImageView
	btn     *walk.PushButton
	state   *walk.Label
	bmpL    *walk.Bitmap
	bmpD    *walk.Bitmap
}

type appUI struct {
	mw         *walk.MainWindow
	meta       *core.Meta
	userDir    string
	cards      []*themeCard
	logView    *walk.TextEdit
	logFile    *os.File
	status     *walk.Label
	curLabel   *walk.Label
	weaselLabel *walk.Label
	darkCheck  *walk.CheckBox
	installBtn *walk.PushButton
	actionBtns []*walk.PushButton
	busy       bool
	current    string
	installed  bool
}

func guiRun() error {
	meta, err := core.LoadMeta()
	if err != nil {
		return err
	}
	userDir, err := core.ResolveUserDir("")
	if err != nil {
		return err
	}
	ui := &appUI{meta: meta, userDir: userDir}

	logDir := filepath.Join(os.Getenv("APPDATA"), "RimeAnimeThemes")
	_ = os.MkdirAll(logDir, 0755)
	ui.logFile, _ = os.OpenFile(filepath.Join(logDir, "app.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)

	mw, err := walk.NewMainWindow()
	if err != nil {
		return err
	}
	ui.mw = mw
	mw.SetTitle("雾凇拼音 · 卡通主题管理器 v" + meta.AppVersion)
	mw.SetSize(walk.Size{Width: 1000, Height: 920})
	mw.SetMinMaxSize(walk.Size{Width: 960, Height: 840}, walk.Size{Width: 0, Height: 0})
	mw.SetBackground(brush(walk.RGB(245, 248, 252)))
	if f, err := walk.NewFont("Microsoft YaHei UI", 9, 0); err == nil {
		mw.SetFont(f)
	}
	root := walk.NewVBoxLayout()
	root.SetMargins(walk.Margins{HNear: 14, VNear: 12, HFar: 14, VFar: 12})
	root.SetSpacing(10)
	if err := mw.SetLayout(root); err != nil {
		return err
	}

	// 横幅
	banner, err := ui.bitmap("gui/banner_small.png")
	if err != nil {
		return err
	}
	biv, _ := walk.NewImageView(mw)
	biv.SetImage(banner)
	biv.SetMinMaxSize(walk.Size{Width: 940, Height: 120}, walk.Size{Width: 940, Height: 120})

	// 主题卡片 2x2（两行，每行两张，等宽拉伸）
	rowsComp, _ := walk.NewComposite(mw)
	rows := walk.NewVBoxLayout()
	rows.SetSpacing(10)
	rowsComp.SetLayout(rows)
	for r := 0; r < 2; r++ {
		rowComp, _ := walk.NewComposite(rowsComp)
		h := walk.NewHBoxLayout()
		h.SetSpacing(10)
		rowComp.SetLayout(h)
		for c := 0; c < 2; c++ {
			t := meta.Themes[r*2+c]
			comp, err := ui.addCard(rowComp, t)
			if err != nil {
				return err
			}
			h.SetStretchFactor(comp, 1)
		}
	}

	// 选项行
	optComp, _ := walk.NewComposite(mw)
	opt := walk.NewHBoxLayout()
	opt.SetSpacing(20)
	opt.SetMargins(walk.Margins{HNear: 2, VNear: 0, HFar: 2, VFar: 0})
	optComp.SetLayout(opt)
	ui.darkCheck, _ = walk.NewCheckBox(optComp)
	ui.darkCheck.SetText("预览深色模式")
	ui.darkCheck.CheckedChanged().Attach(func() { ui.refreshCardImages() })
	ui.curLabel, _ = walk.NewLabel(optComp)
	ui.curLabel.SetText("当前主题: 检测中…")
	ui.weaselLabel, _ = walk.NewLabel(optComp)
	ui.weaselLabel.SetText("小狼毫: 检测中…")

	// 操作行
	actComp, _ := walk.NewComposite(mw)
	act := walk.NewHBoxLayout()
	act.SetSpacing(10)
	act.SetMargins(walk.Margins{HNear: 0, VNear: 0, HFar: 0, VFar: 0})
	actComp.SetLayout(act)
	ui.installBtn = ui.actionButton(actComp, "安装主题包", ui.onInstall)
	ui.actionButton(actComp, "重新部署", ui.onDeploy)
	ui.actionButton(actComp, "打开用户目录", ui.onOpenDir)
	ui.actionButton(actComp, "恢复最近备份", ui.onRestore)
	ui.actionButton(actComp, "下载小狼毫", ui.onDownload)

	// 日志
	ui.logView, _ = walk.NewTextEdit(mw)
	ui.logView.SetReadOnly(true)
	ui.logView.SetMinMaxSize(walk.Size{Width: 0, Height: 120}, walk.Size{Width: 16384, Height: 200})
	if f, err := walk.NewFont("Consolas", 9, 0); err == nil {
		ui.logView.SetFont(f)
	}

	ui.status, _ = walk.NewLabel(mw)
	ui.status.SetText("就绪")

	mw.Show()
	ui.logf("用户目录: %s", ui.userDir)
	ui.logf("首次使用请先「安装主题包」（需已安装小狼毫），随后点击卡片按钮切换主题")
	go ui.refresh()
	mw.Run()
	return nil
}

func (ui *appUI) bitmap(rel string) (*walk.Bitmap, error) {
	b, err := core.Embedded.ReadFile("embedded/assets/" + rel)
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return walk.NewBitmapFromImage(img)
}

func (ui *appUI) addCard(parent walk.Container, t core.Theme) (*walk.Composite, error) {
	comp, _ := walk.NewComposite(parent)
	v := walk.NewVBoxLayout()
	v.SetMargins(walk.Margins{HNear: 10, VNear: 10, HFar: 10, VFar: 10})
	v.SetSpacing(6)
	comp.SetLayout(v)
	comp.SetBackground(brush(walk.RGB(255, 255, 255)))

	bmpL, err := ui.bitmap("gui/" + t.GUILight)
	if err != nil {
		return nil, err
	}
	bmpD, err := ui.bitmap("gui/" + t.GUIDark)
	if err != nil {
		return nil, err
	}
	iv, _ := walk.NewImageView(comp)
	iv.SetImage(bmpL)
	iv.SetMinMaxSize(walk.Size{Width: 420, Height: 140}, walk.Size{Width: 420, Height: 140})

	row, _ := walk.NewComposite(comp)
	h := walk.NewHBoxLayout()
	h.SetSpacing(10)
	h.SetMargins(walk.Margins{HNear: 0, VNear: 0, HFar: 0, VFar: 0})
	row.SetLayout(h)
	name, _ := walk.NewLabel(row)
	name.SetText(t.Name + " · " + t.En)
	if f, err := walk.NewFont("Microsoft YaHei UI", 10, walk.FontBold); err == nil {
		name.SetFont(f)
	}
	state, _ := walk.NewLabel(row)
	state.SetTextColor(hexColor(t.Accent))

	desc, _ := walk.NewLabel(comp)
	desc.SetText(t.Desc)
	desc.SetTextColor(walk.RGB(120, 132, 145))

	btn, _ := walk.NewPushButton(comp)
	btn.SetText("应用此主题")
	btn.Clicked().Attach(func() { ui.onSwitch(t) })

	ui.cards = append(ui.cards, &themeCard{theme: t, comp: comp, iv: iv, btn: btn, state: state, bmpL: bmpL, bmpD: bmpD})
	ui.actionBtns = append(ui.actionBtns, btn)
	return comp, nil
}

func (ui *appUI) actionButton(parent walk.Container, text string, fn func()) *walk.PushButton {
	btn, _ := walk.NewPushButton(parent)
	btn.SetText(text)
	btn.Clicked().Attach(fn)
	ui.actionBtns = append(ui.actionBtns, btn)
	return btn
}


func brush(c walk.Color) walk.Brush {
	b, _ := walk.NewSolidColorBrush(c)
	return b
}

func (ui *appUI) logLine(s string) { ui.logf("%s", s) }

func hexColor(h string) walk.Color {
	h = strings.TrimPrefix(h, "#")
	var r, g, b uint8
	fmt.Sscanf(h, "%02x%02x%02x", &r, &g, &b)
	return walk.RGB(r, g, b)
}

func mixWhite(h string, t float64) walk.Color {
	h = strings.TrimPrefix(h, "#")
	var r, g, b uint8
	fmt.Sscanf(h, "%02x%02x%02x", &r, &g, &b)
	mix := func(c uint8) uint8 { return uint8(float64(c) + (255-float64(c))*t) }
	return walk.RGB(mix(r), mix(g), mix(b))
}

func (ui *appUI) refreshCardImages() {
	dark := ui.darkCheck.Checked()
	for _, c := range ui.cards {
		if dark {
			c.iv.SetImage(c.bmpD)
		} else {
			c.iv.SetImage(c.bmpL)
		}
	}
}

func (ui *appUI) logf(format string, args ...interface{}) {
	line := "[" + time.Now().Format("15:04:05") + "] " + fmt.Sprintf(format, args...) + "\r\n"
	if ui.logFile != nil {
		ui.logFile.WriteString(line)
	}
	ui.mw.Synchronize(func() {
		ui.logView.AppendText(line)
		s := ui.logView.Text()
		ui.logView.SetTextSelection(len(s), len(s))
	})
}

func (ui *appUI) setBusy(b bool) {
	ui.busy = b
	for _, btn := range ui.actionBtns {
		btn.SetEnabled(!b)
	}
	if b {
		ui.status.SetText("正在执行，请稍候…")
	}
}

func (ui *appUI) runOp(name string, op func() error) {
	if ui.busy {
		return
	}
	ui.setBusy(true)
	go func() {
		err := op()
		ui.mw.Synchronize(func() {
			ui.setBusy(false)
			if err != nil {
				ui.logf("%s 失败: %v", name, err)
				ui.status.SetText(name + " 失败")
				walk.MsgBox(ui.mw, name, err.Error(), walk.MsgBoxOK|walk.MsgBoxIconError)
			} else {
				ui.logf("%s 完成", name)
				ui.status.SetText(name + " 完成")
			}
			ui.refresh()
		})
	}()
}

func (ui *appUI) refresh() {
	s, err := core.Status(ui.userDir)
	ui.mw.Synchronize(func() {
		if err != nil {
			ui.status.SetText("状态读取失败: " + err.Error())
			return
		}
		ui.current = s.CurrentTheme
		ui.installed = s.Installed
		if s.Installed {
			ui.installBtn.SetText("修复 / 更新主题包")
		} else {
			ui.installBtn.SetText("安装主题包")
		}
		name := s.CurrentTheme
		for _, t := range ui.meta.Themes {
			if t.ID == s.CurrentTheme {
				name = t.Name
			}
		}
		if name == "" {
			name = "未安装"
		}
		ui.curLabel.SetText("当前主题: " + name)
		if s.WeaselDir != "" {
			ui.weaselLabel.SetText("小狼毫: " + s.WeaselDir)
			ui.weaselLabel.SetTextColor(walk.RGB(46, 125, 50))
		} else {
			ui.weaselLabel.SetText("小狼毫: 未检测到（点「下载小狼毫」）")
			ui.weaselLabel.SetTextColor(walk.RGB(198, 40, 40))
		}
		for _, c := range ui.cards {
			if c.theme.ID == s.CurrentTheme {
				c.comp.SetBackground(brush(mixWhite(c.theme.Accent, 0.90)))
				c.state.SetText("使用中")
				c.btn.SetText("重新应用")
			} else {
				c.comp.SetBackground(brush(walk.RGB(255, 255, 255)))
				c.state.SetText("")
				c.btn.SetText("应用此主题")
			}
		}
		run := "未运行"
		if s.ServerRunning {
			run = "运行中"
		}
		ui.status.SetText(fmt.Sprintf("就绪 · 备份 %d 份 · 小狼毫服务%s", s.BackupCount, run))
	})
}

func (ui *appUI) onInstall() {
	if ui.installed {
		ret := walk.MsgBox(ui.mw, "确认修复 / 更新",
			"将重新释放雾凇拼音与主题文件，并覆盖 weasel.custom.yaml。\n原配置会先自动备份到 Rime.backup.* 目录。\n\n继续？",
			walk.MsgBoxOKCancel|walk.MsgBoxIconWarning)
		if ret != walk.DlgCmdOK {
			return
		}
	}
	ui.runOp("安装主题包", func() error {
		return core.Install(core.InstallOptions{UserDir: ui.userDir, Log: ui.logLine})
	})
}

func (ui *appUI) onSwitch(t core.Theme) {
	ui.runOp("切换主题「"+t.Name+"」", func() error {
		return core.SwitchTheme(ui.userDir, t.ID, false, ui.logLine)
	})
}

func (ui *appUI) onDeploy() {
	ui.runOp("重新部署", func() error { return core.Deploy(ui.logLine) })
}

func (ui *appUI) onOpenDir() {
	_ = os.MkdirAll(ui.userDir, 0755)
	_ = exec.Command("explorer.exe", ui.userDir).Start()
}

func (ui *appUI) onRestore() {
	ret := walk.MsgBox(ui.mw, "确认恢复",
		"将用最近的备份覆盖当前配置（恢复前会先再备份一次当前状态）。\n\n继续？",
		walk.MsgBoxOKCancel|walk.MsgBoxIconWarning)
	if ret != walk.DlgCmdOK {
		return
	}
	ui.runOp("恢复备份", func() error {
		return core.RestoreBackup(ui.userDir, "latest", false, ui.logLine)
	})
}

func (ui *appUI) onDownload() {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler",
		"https://github.com/rime/weasel/releases/latest").Start()
}