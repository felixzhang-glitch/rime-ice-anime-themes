@echo off
rem Windows 本机构建（需 Go 1.26+ / Python 3.8+ 含 Pillow / git）
cd /d %~dp0

where go >nul 2>nul || (echo [错误] 未找到 go & exit /b 1)
where python >nul 2>nul || (echo [错误] 未找到 python & exit /b 1)

if not exist vendor\rime-ice git clone --depth 1 https://github.com/iDvel/rime-ice vendor\rime-ice
python tools\gen_assets.py || exit /b 1
python tools\prepare_embed.py || exit /b 1

cd app
go install github.com/tc-hib/go-winres@latest
go-winres make || exit /b 1
go build -trimpath -ldflags "-s -w -H windowsgui" -o ..\dist\RimeAnimeThemes.exe . || exit /b 1
echo OK: dist\RimeAnimeThemes.exe