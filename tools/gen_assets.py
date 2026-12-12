#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
rime-ice-anime-themes 资产生成器
生成：weasel.custom.yaml / themes.json / 候选窗预览图(浅+深) / GUI 横幅 / 图标
颜色统一由 RGB 换算为 weasel 默认 ABGR(0xBBGGRR / 0xAABBGGRR)，避免手写错序
"""
import json
import os
from PIL import Image, ImageDraw, ImageFont, ImageFilter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASSETS = os.path.join(ROOT, "assets")
FONT_PATH = os.path.join(ROOT, "tools", "fonts", "NotoSansSC.ttf")
FALLBACK_FONT = "/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf"

APP_VERSION = "1.0.0"
AUTHOR = "felixzhang-glitch <github.com/felixzhang-glitch/rime-ice-anime-themes>"

# ---------------------------------------------------------------- themes
# 每套主题：浅色 + 深色。字段与 weasel preset_color_schemes 对齐
THEMES = [
    dict(
        id="anime_doraemon", name="哆啦A梦", en="Doraemon",
        desc="蓝白机身 · 红项圈编号 · 铃铛黄标记",
        accent="#0F9FE8",
        code="duolaameng",
        samples=["哆啦A梦", "铜锣烧", "任意门", "竹蜻蜓", "四次元口袋"],
        light=dict(
            back="#FFFFFF", border="#0F9FE8",
            text="#0B6FB8", candidate="#24313D",
            label="#E60012", comment="#8598A6",
            hilited_back="#D9EFFC", hilited_text="#0B6FB8",
            hc_back="#0F9FE8", hc_text="#FFFFFF",
            h_label="#FFFFFF", h_comment="#EAF7FF",
            mark="#F5C518", shadow_alpha=0x30,
        ),
        dark=dict(
            back="#14212B", border="#2FB3F5",
            text="#7FD0FF", candidate="#E6F2FA",
            label="#FF7A8A", comment="#7E97A8",
            hilited_back="#1D3A4D", hilited_text="#9FDBFF",
            hc_back="#0F9FE8", hc_text="#FFFFFF",
            h_label="#FFFFFF", h_comment="#EAF7FF",
            mark="#F5C518", shadow_alpha=0x50,
        ),
    ),
    dict(
        id="anime_inuyasha", name="犬夜叉", en="Inuyasha",
        desc="火鼠裘红 · 白衣底色 · 铁碎牙金标记",
        accent="#C0392B",
        code="quanyecha",
        samples=["犬夜叉", "铁碎牙", "四魂之玉", "戈薇", "风之伤"],
        light=dict(
            back="#FFFDFC", border="#C0392B",
            text="#8E2B20", candidate="#3B2B2A",
            label="#C0392B", comment="#A2938E",
            hilited_back="#F7E1DC", hilited_text="#8E2B20",
            hc_back="#C0392B", hc_text="#FFFFFF",
            h_label="#FFE3DE", h_comment="#FFE3DE",
            mark="#D4A017", shadow_alpha=0x30,
        ),
        dark=dict(
            back="#231715", border="#E74C3C",
            text="#FF9A8A", candidate="#F2E7E4",
            label="#FF8A7A", comment="#9C8781",
            hilited_back="#3A2320", hilited_text="#FFB3A6",
            hc_back="#C0392B", hc_text="#FFFFFF",
            h_label="#FFE3DE", h_comment="#FFE3DE",
            mark="#F1C40F", shadow_alpha=0x50,
        ),
    ),
    dict(
        id="anime_conan", name="柯南", en="Conan",
        desc="西装蓝 · 蝴蝶结红编号 · 真相只有一个",
        accent="#1E5AA8",
        code="kenan",
        samples=["柯南", "新一", "真相只有一个", "毛利兰", "少年侦探团"],
        light=dict(
            back="#FFFFFF", border="#1E5AA8",
            text="#123C74", candidate="#1C2B3F",
            label="#D32F2F", comment="#71869C",
            hilited_back="#DCE8F7", hilited_text="#123C74",
            hc_back="#1E5AA8", hc_text="#FFFFFF",
            h_label="#FFFFFF", h_comment="#E3EDFA",
            mark="#D32F2F", shadow_alpha=0x30,
        ),
        dark=dict(
            back="#121B29", border="#4A86D8",
            text="#8FB8EE", candidate="#E6EDF6",
            label="#FF7B72", comment="#7E92AB",
            hilited_back="#1D3050", hilited_text="#A9CBF5",
            hc_back="#1E5AA8", hc_text="#FFFFFF",
            h_label="#FFFFFF", h_comment="#E3EDFA",
            mark="#FF7B72", shadow_alpha=0x50,
        ),
    ),
    dict(
        id="anime_pandalian", name="魔豆传奇", en="Pandalian",
        desc="熊猫黑白 · 魔豆绿 · 嫩芽标记",
        accent="#3E9B4F",
        code="modouchuanqi",
        samples=["魔豆传奇", "魔豆", "熊猫", "豆豆", "发芽"],
        light=dict(
            back="#FFFFFF", border="#2E7D32",
            text="#1E5B28", candidate="#24312A",
            label="#2E7D32", comment="#7C8A72",
            hilited_back="#E2F2E4", hilited_text="#1E5B28",
            hc_back="#3E9B4F", hc_text="#FFFFFF",
            h_label="#FFFFFF", h_comment="#EFF8F0",
            mark="#8BC34A", shadow_alpha=0x30,
        ),
        dark=dict(
            back="#151F17", border="#4CAF50",
            text="#A5D6A7", candidate="#E8F0E8",
            label="#8BC34A", comment="#7E9278",
            hilited_back="#22392A", hilited_text="#B9E0BB",
            hc_back="#2E7D32", hc_text="#FFFFFF",
            h_label="#FFFFFF", h_comment="#EFF8F0",
            mark="#CDDC39", shadow_alpha=0x50,
        ),
    ),
]

# ---------------------------------------------------------------- helpers
def hex2rgb(h):
    h = h.lstrip("#")
    return tuple(int(h[i:i + 2], 16) for i in (0, 2, 4))


def abgr(h, alpha=0):
    r, g, b = hex2rgb(h)
    if alpha:
        return "0x%02X%02X%02X%02X" % (alpha, b, g, r)
    return "0x%02X%02X%02X" % (b, g, r)


def mix(h1, h2, t):
    """h1 向 h2 混合 t 比例"""
    a, b = hex2rgb(h1), hex2rgb(h2)
    return "#%02X%02X%02X" % tuple(round(a[i] + (b[i] - a[i]) * t) for i in range(3))


_font_cache = {}
def font(size, weight=400):
    key = (size, weight)
    if key not in _font_cache:
        path = FONT_PATH if os.path.exists(FONT_PATH) else FALLBACK_FONT
        f = ImageFont.truetype(path, size)
        try:
            f.set_variation_by_axes([weight])
        except Exception:
            pass
        _font_cache[key] = f
    return _font_cache[key]


def rounded_shadow(size, box, radius, alpha=70, blur=10, offset=(0, 6)):
    """独立阴影图层"""
    layer = Image.new("RGBA", size, (0, 0, 0, 0))
    d = ImageDraw.Draw(layer)
    x0, y0, x1, y1 = box
    d.rounded_rectangle([x0 + offset[0], y0 + offset[1], x1 + offset[0], y1 + offset[1]],
                        radius=radius, fill=(15, 23, 32, alpha))
    return layer.filter(ImageFilter.GaussianBlur(blur))


def text_w(d, s, f):
    return d.textlength(s, font=f)

# ---------------------------------------------------------------- preview
def draw_preview(theme, variant, scale=2):
    """候选窗效果图。scale=2 输出 840x280（weasel preview 目录用）"""
    p = theme[variant]
    dark = variant == "dark"
    W, H = 420 * scale, 140 * scale
    accent = theme["accent"]
    bg = mix("#0D1219", accent, 0.10) if dark else mix("#FFFFFF", accent, 0.07)
    img = Image.new("RGBA", (W, H), hex2rgb(bg) + (255,))
    d = ImageDraw.Draw(img)

    # 背景装饰：右上大软圆 + 右下小点阵（抽象图形，不含版权素材）
    deco = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    dd = ImageDraw.Draw(deco)
    ac = hex2rgb(accent)
    dd.ellipse([W - 150 * scale // 2, -60 * scale // 2, W + 60 * scale // 2, 150 * scale // 2],
               fill=ac + (26 if not dark else 40,))
    for i in range(3):
        for j in range(2):
            x = W - (52 + i * 22) * scale // 2
            y = H - (30 + j * 22) * scale // 2
            dd.ellipse([x, y, x + 8 * scale // 2, y + 8 * scale // 2], fill=ac + (36,))
    img = Image.alpha_composite(img, deco)
    d = ImageDraw.Draw(img)

    # 左上角主题名
    chip = "深色" if dark else "浅色"
    f_chip = font(12 * scale, 700)
    d.ellipse([14 * scale, 15 * scale, 24 * scale, 25 * scale], fill=hex2rgb(accent) + (255,))
    d.text((30 * scale, 12 * scale), "%s · %s" % (theme["name"], chip),
           font=f_chip, fill=hex2rgb(p["text"]) + (255,))

    # 候选条：圆角 + 边框 + 阴影（对应 corner_radius 8 / border 2 / shadow）
    bx0, by0, bx1, by1 = 14 * scale, 44 * scale, (420 - 14) * scale, 122 * scale
    radius = 8 * scale
    img = Image.alpha_composite(img, rounded_shadow((W, H), (bx0, by0, bx1, by1),
                                                    radius, alpha=60 if not dark else 110,
                                                    blur=5 * scale, offset=(0, 3 * scale)))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([bx0, by0, bx1, by1], radius=radius,
                        fill=hex2rgb(p["back"]) + (255,),
                        outline=hex2rgb(p["border"]) + (255,), width=1 * scale)

    # 候选内容：自动缩字号保证放得下
    samples = theme["samples"]
    inner_x0 = bx0 + 12 * scale
    inner_x1 = bx1 - 12 * scale
    avail = inner_x1 - inner_x0
    cy = (by0 + by1) // 2

    fs, ls, gap, pad = 15 * scale, 12 * scale, 11 * scale, 6 * scale
    while True:
        f_text, f_label = font(fs, 500), font(ls, 500)
        widths = []
        for i, s in enumerate(samples):
            w = text_w(d, str(i + 1), f_label) + 4 * scale + text_w(d, s, f_text)
            if i == 0:
                w += pad * 2 + 5 * scale  # 高亮 pill 内边距 + mark
            widths.append(w)
        total = sum(widths) + gap * (len(samples) - 1)
        if total <= avail or fs <= 11 * scale:
            break
        fs -= scale
        ls -= scale
        gap = max(6 * scale, gap - scale)

    # Win11 风格 mark（hilited_mark_color）
    mark_h = fs + 6 * scale
    d.rounded_rectangle([inner_x0, cy - mark_h // 2, inner_x0 + 3 * scale, cy + mark_h // 2],
                        radius=2 * scale, fill=hex2rgb(p["mark"]) + (255,))
    x = inner_x0 + 8 * scale
    for i, s in enumerate(samples):
        w = widths[i]
        if i == 0:
            d.rounded_rectangle([x - pad, cy - fs // 2 - pad, x + w - pad, cy + fs // 2 + pad],
                                radius=6 * scale, fill=hex2rgb(p["hc_back"]) + (255,))
            lc, tc = p["h_label"], p["hc_text"]
        else:
            lc, tc = p["label"], p["candidate"]
        label = str(i + 1)
        lw = text_w(d, label, f_label)
        d.text((x, cy - ls // 2 - 1 * scale), label, font=f_label, fill=hex2rgb(lc) + (255,))
        d.text((x + lw + 4 * scale, cy - fs // 2 - 1 * scale), s, font=f_text, fill=hex2rgb(tc) + (255,))
        x += w + gap
    return img

# ---------------------------------------------------------------- banner
def draw_banner():
    W, H = 1880, 240
    img = Image.new("RGBA", (W, H))
    d = ImageDraw.Draw(img)
    c1, c2 = hex2rgb("#F7FAFD"), hex2rgb("#E8F2FB")
    for y in range(H):
        t = y / H
        d.line([(0, y), (W, y)], fill=tuple(round(c1[i] + (c2[i] - c1[i]) * t) for i in range(3)) + (255,))
    d.text((60, 52), "雾凇拼音 · 卡通主题包", font=font(64, 700), fill=hex2rgb("#1F2937") + (255,))
    d.text((62, 150), "哆啦A梦 / 犬夜叉 / 柯南 / 魔豆传奇 · 一键切换 · 自动适配深色模式",
           font=font(30, 400), fill=hex2rgb("#5B6B7C") + (255,))
    for i, t in enumerate(THEMES):
        cx = 1540 + i * 84
        d.ellipse([cx - 30, 90, cx + 30, 150], fill=hex2rgb(t["accent"]) + (255,),
                  outline=(255, 255, 255, 255), width=5)
    return img

# ---------------------------------------------------------------- icon
def draw_icon():
    S = 512
    img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    # 蓝色渐变圆角方块
    grad = Image.new("RGBA", (S, S))
    gd = ImageDraw.Draw(grad)
    c1, c2 = hex2rgb("#2FB3F5"), hex2rgb("#1E5AA8")
    for y in range(S):
        t = y / S
        gd.line([(0, y), (S, y)], fill=tuple(round(c1[i] + (c2[i] - c1[i]) * t) for i in range(3)) + (255,))
    mask = Image.new("L", (S, S), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, S - 1, S - 1], radius=112, fill=255)
    img.paste(grad, (0, 0), mask)
    d = ImageDraw.Draw(img)
    # 白色候选条
    d.rounded_rectangle([86, 196, 426, 316], radius=30, fill=(255, 255, 255, 255))
    # 高亮 pill + 两个候选占位
    d.rounded_rectangle([108, 220, 226, 292], radius=20, fill=hex2rgb("#0F9FE8") + (255,))
    d.rounded_rectangle([248, 242, 306, 270], radius=14, fill=hex2rgb("#C7D2DE") + (255,))
    d.rounded_rectangle([326, 242, 384, 270], radius=14, fill=hex2rgb("#C7D2DE") + (255,))
    # 四主题色点
    for i, c in enumerate(["#E60012", "#F5C518", "#FFFFFF", "#8BC34A"]):
        cx = 142 + i * 78
        d.ellipse([cx - 17, 372, cx + 17, 406], fill=hex2rgb(c) + (255,))
    return img

# ---------------------------------------------------------------- yaml
def scheme_yaml(sid, name, p, indent="  "):
    lines = [
        "%spreset_color_schemes/%s:" % (indent, sid),
        '%s  name: "%s"' % (indent, name),
        '%s  author: "%s"' % (indent, AUTHOR),
    ]
    keys = [
        ("back_color", "back"), ("border_color", "border"),
        ("text_color", "text"), ("candidate_text_color", "candidate"),
        ("label_color", "label"), ("comment_text_color", "comment"),
        ("hilited_text_color", "hilited_text"), ("hilited_back_color", "hilited_back"),
        ("hilited_candidate_text_color", "hc_text"),
        ("hilited_candidate_back_color", "hc_back"),
        ("hilited_label_color", "h_label"),
        ("hilited_comment_text_color", "h_comment"),
        ("hilited_mark_color", "mark"),
    ]
    for ykey, pkey in keys:
        lines.append("%s  %s: %s" % (indent, ykey, abgr(p[pkey])))
    lines.append("%s  candidate_back_color: %s" % (indent, abgr(p["back"])))
    lines.append("%s  shadow_color: %s" % (indent, abgr("#0F1720", p["shadow_alpha"])))
    lines.append("%s  candidate_shadow_color: 0x00000000" % indent)
    lines.append("%s  hilited_candidate_shadow_color: 0x00000000" % indent)
    return "\n".join(lines)


def gen_weasel_custom(default_id):
    head = """# ====================================================================
#  雾凇拼音 · 卡通主题包  rime-ice-anime-themes v{ver}
#  本文件由「卡通主题管理器」生成与维护，请勿手动改动结构
#  切换主题：修改下方 style/color_scheme 与 style/color_scheme_dark
#  如需自定义其他样式，建议另建 weasel.custom.yaml 之外的补丁前先备份
# ====================================================================
patch:
  style/color_scheme: {sid}
  style/color_scheme_dark: {sid}_dark
  style/horizontal: true
  style/inline_preedit: true
  style/layout/border_width: 2
  style/layout/corner_radius: 8
  style/layout/round_corner: 8
  style/layout/candidate_spacing: 14
  style/layout/hilite_padding: 8
  style/layout/shadow_radius: 6
  style/layout/shadow_offset_x: 0
  style/layout/shadow_offset_y: 2
""".format(ver=APP_VERSION, sid=default_id)
    blocks = [head]
    for t in THEMES:
        blocks.append(scheme_yaml(t["id"], "%s／%s · 浅色" % (t["name"], t["en"]), t["light"]))
        blocks.append(scheme_yaml(t["id"] + "_dark", "%s／%s · 深色" % (t["name"], t["en"]), t["dark"]))
    return "\n".join(blocks) + "\n"

# ---------------------------------------------------------------- main
def main():
    os.makedirs(os.path.join(ASSETS, "preview"), exist_ok=True)
    os.makedirs(os.path.join(ASSETS, "gui"), exist_ok=True)
    os.makedirs(os.path.join(ROOT, "app", "winres"), exist_ok=True)

    default_id = THEMES[0]["id"]
    with open(os.path.join(ASSETS, "weasel.custom.yaml"), "w", encoding="utf-8") as f:
        f.write(gen_weasel_custom(default_id))

    meta = dict(app_version=APP_VERSION, default_theme=default_id, themes=[])
    for t in THEMES:
        for variant in ("light", "dark"):
            big = draw_preview(t, variant, scale=2)
            suffix = "" if variant == "light" else "_dark"
            # weasel「输入法设定」预览目录要求命名 color_scheme_<id>.png
            big.save(os.path.join(ASSETS, "preview", "color_scheme_%s%s.png" % (t["id"], suffix)))
            small = big.resize((420, 140), Image.LANCZOS)
            small.save(os.path.join(ASSETS, "gui", "gui_%s%s.png" % (t["id"], suffix)))
        meta["themes"].append(dict(
            id=t["id"], name=t["name"], en=t["en"], desc=t["desc"],
            accent=t["accent"], code=t["code"], samples=t["samples"],
            preview_light="color_scheme_%s.png" % t["id"],
            preview_dark="color_scheme_%s_dark.png" % t["id"],
            gui_light="gui_%s.png" % t["id"],
            gui_dark="gui_%s_dark.png" % t["id"],
        ))
    with open(os.path.join(ASSETS, "themes.json"), "w", encoding="utf-8") as f:
        json.dump(meta, f, ensure_ascii=False, indent=2)

    banner = draw_banner()
    banner.save(os.path.join(ASSETS, "gui", "banner.png"))
    banner.resize((940, 120), Image.LANCZOS).save(os.path.join(ASSETS, "gui", "banner_small.png"))

    icon = draw_icon()
    icon.save(os.path.join(ASSETS, "gui", "icon.png"))
    icon.save(os.path.join(ASSETS, "gui", "icon.ico"),
              sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)])
    icon.save(os.path.join(ROOT, "app", "winres", "icon.png"))

    print("assets generated:")
    for root, _, files in os.walk(ASSETS):
        for name in sorted(files):
            p = os.path.join(root, name)
            print("  %8d  %s" % (os.path.getsize(p), os.path.relpath(p, ROOT)))


if __name__ == "__main__":
    main()