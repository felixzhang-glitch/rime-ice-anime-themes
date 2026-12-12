# rime-ice-anime-themes

雾凇拼音（rime-ice）卡通主题包 + Windows 主题管理器，单文件 exe，离线安装

内置四套主题，每套含浅色 / 深色双配色，跟随 Windows 深色模式自动切换：

| 主题 | 配色意象 | 预览 |
|---|---|---|
| 哆啦A梦（默认） | 蓝白机身 · 红项圈编号 · 铃铛黄标记 | ![哆啦A梦](assets/gui/gui_anime_doraemon.png) |
| 犬夜叉 | 火鼠裘红 · 白衣底色 · 铁碎牙金标记 | ![犬夜叉](assets/gui/gui_anime_inuyasha.png) |
| 柯南 | 西装蓝 · 蝴蝶结红编号 | ![柯南](assets/gui/gui_anime_conan.png) |
| 魔豆传奇 | 熊猫黑白 · 魔豆绿 · 嫩芽标记 | ![魔豆传奇](assets/gui/gui_anime_pandalian.png) |

深色变体见 `assets/gui/gui_*_dark.png`。全部为原创配色设计，不含任何版权图片素材

## 功能

- 内嵌完整 rime-ice（commit 见 `version` 命令），gzip 压缩进 exe，安装无需联网
- 一键安装：自动备份原 `%APPDATA%\Rime` 到 `Rime.backup.<时间戳>`，不删除任何用户自有文件
- 图形界面切换主题，实时预览浅色 / 深色效果，自动调用小狼毫部署
- 预览图同步写入用户目录 `preview/`，小狼毫「输入法设定」里可直接看到皮肤效果
- 自动探测小狼毫安装目录（优先从运行中的 WeaselServer.exe 进程定位），支持手动指定
- 备份列表 / 恢复（恢复前会先再备份一次当前状态）
- 完整 CLI，可脚本化；核心逻辑跨平台，带单元测试

## 快速开始

1. 安装 [小狼毫](https://rime.im/download/)（建议 0.15+，深色模式自适应需要）
2. 双击 `dist/RimeAnimeThemes.exe`
3. 点「安装主题包」→ 等待部署完成（首次含腾讯大词库，可能需要几分钟）
4. 点任意主题卡片的「应用此主题」

未签名 exe 首次运行可能触发 SmartScreen：「更多信息」→「仍要运行」

## CLI

```
RimeAnimeThemes.exe                 图形界面
RimeAnimeThemes.exe install [主题]  安装（自动备份 + 部署）
RimeAnimeThemes.exe theme <主题>    切换主题
RimeAnimeThemes.exe theme list      列出主题
RimeAnimeThemes.exe deploy          重新部署
RimeAnimeThemes.exe status          状态
RimeAnimeThemes.exe backups         备份列表
RimeAnimeThemes.exe restore [名称]  恢复备份（默认 latest）
RimeAnimeThemes.exe version         版本

通用: --user-dir <目录> --weasel-dir <目录> --no-deploy --no-backup
主题可用 id / 短名 / 中文名: anime_doraemon | doraemon | 哆啦A梦
```

## 目录结构

```
app/            Go 源码（core 跨平台核心 + windows GUI/探测）
assets/         生成的主题 yaml、预览图、横幅、图标
tools/          资产生成 / 内嵌打包 / rime-ice 更新脚本
vendor/rime-ice 上游源码（git 忽略，脚本拉取）
dist/           构建产物 exe（git 忽略）
```

## 从源码构建

依赖：Go 1.26+、Python 3.8+（Pillow）、git

Windows 本机：`build.bat`
Linux 交叉编译：`build.sh`（产物同样是 Windows exe，无需 cgo）

流程：`gen_assets.py` 生成主题与图片 → `prepare_embed.py` 把 rime-ice gzip 内嵌 →
`go-winres make` 生成图标与 manifest → `go build -H windowsgui`

更新上游词库：`tools/update-rime-ice.sh` 后重新构建

## 自定义主题

改 `tools/gen_assets.py` 里的 `THEMES`（颜色用 RGB  hex，脚本自动换算 weasel 的 ABGR），
重新运行生成 + 构建即可。配色字段与 weasel `preset_color_schemes` 一一对应

## 许可与致谢

- 本项目 GPL-3.0（与 rime-ice 一致），见 [LICENSE](LICENSE)
- [rime-ice](https://github.com/iDvel/rime-ice) 雾凇拼音：词库与方案，GPLv3
- [Rime](https://rime.im) / [小狼毫](https://github.com/rime/weasel)：输入法引擎与前端
- [walk](https://github.com/lxn/walk)：Windows GUI 库
- 主题名致敬相关动漫作品，配色为原创设计，未使用任何官方素材