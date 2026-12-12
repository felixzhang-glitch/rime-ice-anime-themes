package core

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRewriteScheme(t *testing.T) {
	cfg, err := Embedded.ReadFile("embedded/assets/weasel.custom.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if got := CurrentScheme(cfg); got != "anime_doraemon" {
		t.Fatalf("默认主题应为 anime_doraemon, got %q", got)
	}
	out, err := RewriteScheme(cfg, "anime_conan")
	if err != nil {
		t.Fatal(err)
	}
	if got := CurrentScheme(out); got != "anime_conan" {
		t.Fatalf("切换后应为 anime_conan, got %q", got)
	}
	if !bytes.Contains(out, []byte("style/color_scheme_dark: anime_conan_dark")) {
		t.Fatal("深色方案行未同步更新")
	}
	// 幂等
	out2, err := RewriteScheme(out, "anime_conan")
	if err != nil || !bytes.Equal(out, out2) {
		t.Fatal("重复切换应幂等")
	}
	// 非本包文件拒绝改动
	if _, err := RewriteScheme([]byte("patch:\n  style/color_scheme: aqua\n"), "anime_conan"); err == nil {
		t.Fatal("应拒绝非本包生成的配置")
	}
}

func TestFindTheme(t *testing.T) {
	m, err := LoadMeta()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"anime_conan", "conan", "Conan", "柯南"} {
		th, err := FindTheme(m, key)
		if err != nil || th.ID != "anime_conan" {
			t.Fatalf("key=%q 应命中 anime_conan, got %v err=%v", key, th, err)
		}
	}
	if _, err := FindTheme(m, "不存在"); err == nil {
		t.Fatal("未知主题应报错")
	}
}

func TestEmbeddedIntegrity(t *testing.T) {
	keys := []string{
		"embedded/rimeice/rime_ice.schema.yaml.gz",
		"embedded/rimeice/default.yaml.gz",
		"embedded/rimeice/weasel.yaml.gz",
		"embedded/rimeice/cn_dicts/tencent.dict.yaml.gz",
		"embedded/rimeice/cn_dicts/base.dict.yaml.gz",
		"embedded/rimeice/LICENSE.gz",
		"embedded/assets/themes.json",
		"embedded/assets/weasel.custom.yaml",
		"embedded/version.json",
	}
	for _, k := range keys {
		if _, err := Embedded.ReadFile(k); err != nil {
			t.Fatalf("内嵌缺少 %s: %v", k, err)
		}
	}
	n := 0
	err := fs.WalkDir(Embedded, "embedded/rimeice", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := Embedded.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		zr, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer zr.Close()
		b, err := io.ReadAll(zr)
		if err != nil {
			return err
		}
		if len(b) == 0 {
			t.Fatalf("空文件: %s", path)
		}
		n++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n < 150 {
		t.Fatalf("rime-ice 文件数异常: %d", n)
	}
	t.Logf("rime-ice 内嵌文件 %d 个，全部可解压", n)
}

func TestInstallSwitchBackupRestore(t *testing.T) {
	dir := t.TempDir()
	userDir := filepath.Join(dir, "Rime")
	logs := []string{}
	logf := func(s string) { logs = append(logs, s) }

	// 全新安装（无部署）
	err := Install(InstallOptions{UserDir: userDir, NoDeploy: true, NoBackup: true, Log: logf})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"rime_ice.schema.yaml", "default.yaml", "weasel.custom.yaml",
		"cn_dicts/tencent.dict.yaml", "preview/color_scheme_anime_doraemon.png", StateName} {
		if _, err := os.Stat(filepath.Join(userDir, f)); err != nil {
			t.Fatalf("安装后缺少 %s", f)
		}
	}
	// 用户自有文件
	mustWrite(t, filepath.Join(userDir, "my.custom.yaml"), "patch:\n  menu/page_size: 9\n")

	// 二次安装 → 自动备份，且保留用户自有文件
	if err := Install(InstallOptions{UserDir: userDir, NoDeploy: true, Log: logf}); err != nil {
		t.Fatal(err)
	}
	bs, err := ListBackups(userDir)
	if err != nil || len(bs) != 1 {
		t.Fatalf("应产生 1 个备份, got %d err=%v", len(bs), err)
	}
	if _, err := os.Stat(filepath.Join(bs[0].Path, "my.custom.yaml")); err != nil {
		t.Fatal("备份应包含用户自有文件")
	}
	if _, err := os.Stat(filepath.Join(userDir, "my.custom.yaml")); err != nil {
		t.Fatal("安装不应删除用户自有文件")
	}

	// 切换主题
	if err := SwitchTheme(userDir, "inuyasha", true, logf); err != nil {
		t.Fatal(err)
	}
	cfg, _ := os.ReadFile(filepath.Join(userDir, ConfigName))
	if CurrentScheme(cfg) != "anime_inuyasha" {
		t.Fatal("切换未生效")
	}

	// 恢复备份 → 回到安装时的 doraemon
	if err := RestoreBackup(userDir, "latest", true, logf); err != nil {
		t.Fatal(err)
	}
	cfg, _ = os.ReadFile(filepath.Join(userDir, ConfigName))
	if CurrentScheme(cfg) != "anime_doraemon" {
		t.Fatalf("恢复后应回到 anime_doraemon, got %q", CurrentScheme(cfg))
	}
	// 恢复前应先备份当前状态 → 现在共 3 个备份（二次安装1 + 恢复前1 + ？)
	bs, _ = ListBackups(userDir)
	if len(bs) < 2 {
		t.Fatalf("恢复前应先备份当前状态, 备份数=%d", len(bs))
	}

	st, err := Status(userDir)
	if err != nil || !st.Installed || !st.RimeIce {
		t.Fatalf("状态异常: %+v err=%v", st, err)
	}
	_ = logs
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestNoSymlinkEscape(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(src, "a.txt"), "hello")
	outside := filepath.Join(dir, "outside")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(outside, "secret.txt"), "secret")
	if err := os.Symlink(outside, filepath.Join(src, "link")); err != nil {
		t.Skip("无符号链接权限")
	}
	if err := copyTree(src, dst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "link", "secret.txt")); !os.IsNotExist(err) {
		t.Fatal("copyTree 不应跟随符号链接")
	}
	if !strings.HasSuffix(dst, "dst") {
		t.Fatal("unreachable")
	}
}