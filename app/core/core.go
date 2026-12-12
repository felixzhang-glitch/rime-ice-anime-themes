// Package core 主题包核心逻辑：安装 / 备份 / 切换 / 恢复，跨平台可测试
package core

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	Marker     = "rime-ice-anime-themes"
	ConfigName = "weasel.custom.yaml"
	StateName  = ".anime-themes.json"
)

// WeaselDirOverride 命令行 --weasel-dir 覆盖自动探测
var WeaselDirOverride string

type Theme struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	En           string   `json:"en"`
	Desc         string   `json:"desc"`
	Accent       string   `json:"accent"`
	Code         string   `json:"code"`
	Samples      []string `json:"samples"`
	PreviewLight string   `json:"preview_light"`
	PreviewDark  string   `json:"preview_dark"`
	GUILight     string   `json:"gui_light"`
	GUIDark      string   `json:"gui_dark"`
}

type Meta struct {
	AppVersion   string  `json:"app_version"`
	DefaultTheme string  `json:"default_theme"`
	Themes       []Theme `json:"themes"`
}

type Version struct {
	AppVersion    string `json:"app_version"`
	RimeIceCommit string `json:"rime_ice_commit"`
	RimeIceDate   string `json:"rime_ice_date"`
	BuiltAt       string `json:"built_at"`
}

type State struct {
	AppVersion    string `json:"app_version"`
	Theme         string `json:"theme"`
	InstalledAt   string `json:"installed_at"`
	RimeIceCommit string `json:"rime_ice_commit"`
}

func LoadMeta() (*Meta, error) {
	b, err := Embedded.ReadFile("embedded/assets/themes.json")
	if err != nil {
		return nil, err
	}
	var m Meta
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func LoadVersion() (*Version, error) {
	b, err := Embedded.ReadFile("embedded/version.json")
	if err != nil {
		return nil, err
	}
	var v Version
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// FindTheme 支持完整 id / 短名(doraemon) / 英文名 / 中文名
func FindTheme(m *Meta, key string) (*Theme, error) {
	key = strings.TrimSpace(strings.ToLower(key))
	for i := range m.Themes {
		t := &m.Themes[i]
		if strings.ToLower(t.ID) == key ||
			strings.ToLower(strings.TrimPrefix(t.ID, "anime_")) == key ||
			strings.ToLower(t.En) == key || t.Name == strings.TrimSpace(key) {
			return t, nil
		}
	}
	return nil, fmt.Errorf("未知主题 %q，可用: %s", key, strings.Join(ThemeIDs(m), ", "))
}

func ThemeIDs(m *Meta) []string {
	ids := make([]string, len(m.Themes))
	for i, t := range m.Themes {
		ids[i] = t.ID
	}
	return ids
}

var (
	schemeRe     = regexp.MustCompile(`(?m)^([ \t]*style/color_scheme:[ \t]*)(\S+)[ \t]*$`)
	schemeDarkRe = regexp.MustCompile(`(?m)^([ \t]*style/color_scheme_dark:[ \t]*)\S+[ \t]*$`)
)

// RewriteScheme 只改两行配色指向，其余内容原样保留
func RewriteScheme(data []byte, id string) ([]byte, error) {
	if !strings.Contains(string(data), Marker) {
		return nil, errors.New("weasel.custom.yaml 不是本主题包生成的，请先执行 install")
	}
	if !schemeRe.Match(data) || !schemeDarkRe.Match(data) {
		return nil, errors.New("weasel.custom.yaml 缺少 color_scheme 配置行，请执行 install 修复")
	}
	out := schemeRe.ReplaceAll(data, []byte("${1}"+id))
	out = schemeDarkRe.ReplaceAll(out, []byte("${1}"+id+"_dark"))
	return out, nil
}

func CurrentScheme(data []byte) string {
	m := schemeRe.FindSubmatch(data)
	if m == nil {
		return ""
	}
	return string(m[2])
}

func DefaultUserDir() (string, error) {
	if runtime.GOOS == "windows" {
		appdata := os.Getenv("APPDATA")
		if appdata == "" {
			return "", errors.New("无法定位 %APPDATA%")
		}
		return filepath.Join(appdata, "Rime"), nil
	}
	return "", errors.New("非 Windows 平台请用 --user-dir 指定目录")
}

func ResolveUserDir(override string) (string, error) {
	if override != "" {
		return filepath.Abs(override)
	}
	return DefaultUserDir()
}

type InstallOptions struct {
	UserDir  string
	ThemeID  string
	NoBackup bool
	NoDeploy bool
	Log      func(string)
}

func noopLog(string) {}

func Install(o InstallOptions) error {
	logf := o.Log
	if logf == nil {
		logf = noopLog
	}
	meta, err := LoadMeta()
	if err != nil {
		return err
	}
	theme := &meta.Themes[0]
	for i := range meta.Themes {
		if meta.Themes[i].ID == meta.DefaultTheme {
			theme = &meta.Themes[i]
		}
	}
	if o.ThemeID != "" {
		theme, err = FindTheme(meta, o.ThemeID)
		if err != nil {
			return err
		}
	}
	userDir, err := ResolveUserDir(o.UserDir)
	if err != nil {
		return err
	}
	logf("用户目录: " + userDir)

	if entries, err := os.ReadDir(userDir); err == nil && len(entries) > 0 && !o.NoBackup {
		b, err := CreateBackup(userDir)
		if err != nil {
			return fmt.Errorf("备份失败，已中止安装: %w", err)
		}
		logf("已备份原配置 -> " + b)
	}

	count := 0
	err = fs.WalkDir(Embedded, "embedded/rimeice", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(path, "embedded/rimeice/"), ".gz")
		gr, err := Embedded.Open(path)
		if err != nil {
			return err
		}
		defer gr.Close()
		zr, err := gzip.NewReader(gr)
		if err != nil {
			return err
		}
		defer zr.Close()
		data, err := io.ReadAll(zr)
		if err != nil {
			return err
		}
		dst := filepath.Join(userDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0644); err != nil {
			return err
		}
		count++
		return nil
	})
	if err != nil {
		return fmt.Errorf("释放 rime-ice 失败: %w", err)
	}
	logf(fmt.Sprintf("雾凇拼音 %d 个文件已就位", count))

	cfg, err := Embedded.ReadFile("embedded/assets/" + ConfigName)
	if err != nil {
		return err
	}
	cfg, err = RewriteScheme(cfg, theme.ID)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(userDir, ConfigName), cfg, 0644); err != nil {
		return err
	}

	prevDir := filepath.Join(userDir, "preview")
	if err := os.MkdirAll(prevDir, 0755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(Embedded, "embedded/assets/preview")
	if err != nil {
		return err
	}
	for _, e := range entries {
		b, err := Embedded.ReadFile("embedded/assets/preview/" + e.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(prevDir, e.Name()), b, 0644); err != nil {
			return err
		}
	}
	logf("主题与预览图已写入（小狼毫「输入法设定」可见预览）")

	ver, _ := LoadVersion()
	st := State{AppVersion: meta.AppVersion, Theme: theme.ID,
		InstalledAt: time.Now().Format(time.RFC3339)}
	if ver != nil {
		st.RimeIceCommit = ver.RimeIceCommit
	}
	sb, _ := json.MarshalIndent(st, "", "  ")
	if err := os.WriteFile(filepath.Join(userDir, StateName), sb, 0644); err != nil {
		return err
	}
	logf("默认主题: " + theme.Name + "（" + theme.ID + "）")

	if !o.NoDeploy {
		if err := Deploy(logf); err != nil {
			return fmt.Errorf("文件已安装，但部署失败: %w", err)
		}
	} else {
		logf("跳过部署（--no-deploy）")
	}
	return nil
}

func Deploy(logf func(string)) error {
	if logf == nil {
		logf = noopLog
	}
	dir, err := Platform.FindWeasel()
	if err != nil {
		return err
	}
	logf("小狼毫目录: " + dir)
	return Platform.Deploy(dir, logf)
}

func SwitchTheme(userDir, key string, noDeploy bool, logf func(string)) error {
	if logf == nil {
		logf = noopLog
	}
	meta, err := LoadMeta()
	if err != nil {
		return err
	}
	theme, err := FindTheme(meta, key)
	if err != nil {
		return err
	}
	cfgPath := filepath.Join(userDir, ConfigName)
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return fmt.Errorf("读取 %s 失败，请先执行 install: %w", ConfigName, err)
	}
	out, err := RewriteScheme(data, theme.ID)
	if err != nil {
		return err
	}
	if err := os.WriteFile(cfgPath, out, 0644); err != nil {
		return err
	}
	updateStateTheme(userDir, theme.ID)
	logf("已切换主题: " + theme.Name + "（" + theme.ID + "）")
	if !noDeploy {
		return Deploy(logf)
	}
	logf("跳过部署（--no-deploy），重新部署后生效")
	return nil
}

func updateStateTheme(userDir, id string) {
	p := filepath.Join(userDir, StateName)
	var st State
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	st.Theme = id
	if b, err := json.MarshalIndent(st, "", "  "); err == nil {
		_ = os.WriteFile(p, b, 0644)
	}
}

// ---------------------------------------------------------------- backup

type BackupInfo struct {
	Name    string
	Path    string
	ModTime time.Time
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil // 不跟随符号链接，避免环与越界
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

func CreateBackup(userDir string) (string, error) {
	parent := filepath.Dir(userDir)
	base := "Rime.backup." + time.Now().Format("20060102-150405")
	dst := filepath.Join(parent, base)
	for i := 2; ; i++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		}
		dst = filepath.Join(parent, fmt.Sprintf("%s-%d", base, i))
	}
	if err := copyTree(userDir, dst); err != nil {
		return "", err
	}
	return dst, nil
}

func ListBackups(userDir string) ([]BackupInfo, error) {
	parent := filepath.Dir(userDir)
	entries, err := os.ReadDir(parent)
	if err != nil {
		return nil, err
	}
	var out []BackupInfo
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "Rime.backup.") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupInfo{Name: e.Name(), Path: filepath.Join(parent, e.Name()), ModTime: info.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out, nil
}

func RestoreBackup(userDir, key string, noDeploy bool, logf func(string)) error {
	if logf == nil {
		logf = noopLog
	}
	backups, err := ListBackups(userDir)
	if err != nil || len(backups) == 0 {
		return errors.New("没有可用备份")
	}
	var pick *BackupInfo
	if key == "" || key == "latest" {
		pick = &backups[0]
	} else {
		for i := range backups {
			if backups[i].Name == key {
				pick = &backups[i]
			}
		}
	}
	if pick == nil {
		return fmt.Errorf("未找到备份 %q", key)
	}
	cur, err := CreateBackup(userDir)
	if err != nil {
		return fmt.Errorf("恢复前备份当前状态失败，已中止: %w", err)
	}
	logf("恢复前已先备份当前状态 -> " + cur)
	if err := copyTree(pick.Path, userDir); err != nil {
		return err
	}
	logf("已恢复备份: " + pick.Name)
	if !noDeploy {
		return Deploy(logf)
	}
	return nil
}

// ---------------------------------------------------------------- status

type StatusInfo struct {
	UserDir       string
	Installed     bool
	AppVersion    string
	CurrentTheme  string
	RimeIce       bool
	WeaselDir     string
	WeaselErr     string
	ServerRunning bool
	BackupCount   int
}

func Status(userDir string) (*StatusInfo, error) {
	s := &StatusInfo{UserDir: userDir}
	if data, err := os.ReadFile(filepath.Join(userDir, ConfigName)); err == nil {
		s.Installed = strings.Contains(string(data), Marker)
		s.CurrentTheme = CurrentScheme(data)
	}
	if b, err := os.ReadFile(filepath.Join(userDir, StateName)); err == nil {
		var st State
		if json.Unmarshal(b, &st) == nil {
			s.AppVersion = st.AppVersion
		}
	}
	if _, err := os.Stat(filepath.Join(userDir, "rime_ice.schema.yaml")); err == nil {
		s.RimeIce = true
	}
	if dir, err := Platform.FindWeasel(); err == nil {
		s.WeaselDir = dir
		s.ServerRunning = Platform.ServerRunning()
	} else {
		s.WeaselErr = err.Error()
	}
	if bs, err := ListBackups(userDir); err == nil {
		s.BackupCount = len(bs)
	}
	return s, nil
}