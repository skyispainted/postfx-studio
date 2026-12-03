# PostFX Studio

给序列帧叠加特效图层、实时调参、保存预设、批量出图的本地工具。渲染引擎用 Go 编写，同一份代码编译成 WebAssembly 在浏览器运行，也编译成命令行程序供批处理调用，所以页面预览与最终成品一致。

**在线试用：** https://skyispainted.github.io/postfx-studio/

页面完全在浏览器本地运行，没有后端，也不会上传用户选择的图片。

## 功能

- 图层式特效：添加、删除、开关、拖动排序，选中图层只显示它的参数。
- 22 种内置效果，分为基础光效、新光效、粒子、特殊、调色五组。
- 实时循环预览；可切换深蓝、黑色、浅色、棋盘格或自选图片背景；按住 `C` 或「原图」对比。
- 预设保存到浏览器 localStorage，也可关联本地文件夹，同时保存为 JSON。
- 导出整段 PNG 到 `序列目录/postfx_<预设名>/`，包含 `_preset.json`；原图只读。
- 浏览器不支持目录写入时，自动改为下载 ZIP。
- 同一引擎提供命令行工具，可接入 `make_asset.py` 管线或单独批处理。
- 导入视频：拖入视频或「打开视频…」，选时间段、抽帧帧率、帧数上限、缩放倍率，尺寸或内存过大时给出警告。
- 按颜色抠图：类似 Photoshop「色彩范围」，吸管取底色，蒙版预览，一键应用到全部帧。
- 顶部「1 抠图 / 2 特效」两个标签页，抠图页为蓝色、特效页为金色；抠图页不显示时间线和预设。
- 后台处理不锁界面：预览右上角显示正在进行的任务和进度（渲染预览、抠图、导入视频、导出），导入视频可直接取消。
- 窄的悬浮滚动条，不占用面板宽度，只在悬停或滚动时出现。

## 时间线

预览下方是单循环时间线，横轴是当前序列的 `0 ~ N-1` 帧，每个图层一条轨道。时间线就是图层的第二份视图：点击某一行会选中该图层，左侧只显示它的属性；向下滚到底部有「添加图层」。

- 拖动左侧面板和预览之间的竖分隔条调整属性面板宽度；
- 拖动预览和时间线之间的横分隔条调整时间线高度；
- 鼠标滚轮在预览上调整画面缩放；
- 时间线内部不显示浏览器滚动条，滚轮用于浏览图层，底部是添加图层；
- 拖动片段主体：整体移动入点/出点；
- 拖动片段两端：调整出现和消失的帧；
- 拖动淡入/淡出标记：设置帧数；
- 片段跨接缝时（例如第 80 帧到第 20 帧）会显示为两段，接缝处继续播放；
- 点击轨道空白处跳帧，播放头与预览同步。

轨道数据保存在预设里：

```json
{
  "id": "chase",
  "type": "chase",
  "track": { "start": 12, "end": 74, "fadeIn": 8, "fadeOut": 10 }
}
```

`start` / `end` 是包含端点的 0 基帧号，`end < start` 表示跨接缝；省略 `track` 等于整圈、无淡入淡出。淡入淡出用平滑曲线，叠光图层按透明度缩放，调色图层从原始颜色平滑过渡到调色结果。

## 导入视频

拖入视频文件或点「打开视频…」，弹出导入选项：

- 显示视频尺寸、时长、帧率（播放片刻测得）和总帧数。
- 可设起始 / 结束秒数、抽帧帧率、帧数上限、缩放倍率，或直接填输出宽度。
- 帧数超过上限时自动降低帧率，不截断时长（和 `make_asset.py` 的 `max_frames` 规则一致）。
- 实时显示导入帧数、输出尺寸、每帧特效耗时和内存估计；尺寸偏大给黄色警告，长边超过 1280 或内存超过 2 GB 给红色警告。

解码用浏览器自带的视频解码器，H.264 MP4 和 WebM 都可以；HEVC、ProRes 等浏览器不支持的编码要先转码。

## 抠图

顶部切到「1 抠图」标签页。抠图处理的是导入时的原始帧，可以反复调整或恢复原图；这一页不显示轨道。

- 点击预览取底色，Shift+点击加选底色，Alt+点击选要保留的颜色；不取色时自动用画面边框的颜色。
- 两种方式：
  - **色彩范围**（默认）：按 CIELAB 色差和容差选中底色，可同时去掉多种底色或渐变底。
  - **反混合**：按每个通道离底色的距离反推不透明度，并按底色反预乘还原颜色，光晕、粒子更通透。适合纯色绿幕，算法与 video-matting 管线的 key 模式相同。
- 反混合有「去色边」：压缩视频（4:2:0 色度抽样）会把主体颜色涂到外侧一两圈的底色上，亮度不变、只是颜色偏，反混合会把它当成弱光晕。去色边只保留亮度也有变化的弱覆盖，默认 1，光晕被削弱时调小，0 = 关闭。
- 容差、自动底噪、半透明压暗、去溢色、只保留主体（全部帧合并计算主体区域，避免闪烁）、主体外扩、去杂点、收边、羽化。
- 可切换查看结果 / 蒙版 / 原图。
- 「应用到全部帧 ▸」抠完全部帧并切到「2 特效」，特效从抠好的帧上渲染，标签上显示 ✓；在抠图页点右上角「导出抠图帧」写出透明 PNG 和 `_matte.json`。

命令行同样可用：

```bash
bin/postfx.exe matte -scale 0.23 -o out_dir src_frames_dir      # 默认色彩范围；-params matte.json 可指定 {"mode":"unmix"} 等
```

没有用 AI 抠图模型：浏览器端的模型（RMBG、BiRefNet、MODNet 等）要下载 40~100 MB 权重，每帧 1~30 秒，许可证也大多限制商用。对纯色底素材，按颜色抠图更快，光晕边缘也更自然。

## 图层

| 分组 | 图层 |
|---|---|
| 基础光效 | 扫光、边缘光、外发光、闪点、上升光尘、星芒 |
| 新光效 | 发光描边、轮廓流光、光圈/冲击波、环绕光尘、背后神光 |
| 粒子 | 火星余烬、飘落粒子 |
| 特殊 | 电弧闪电、镜头光斑、整体闪白 |
| 调色 | 调色（色相/饱和/明度/渐变/曲线/锐化）、颜色流动、呼吸明暗、呼吸变色、色差、热浪扭曲 |

调色类图层会修改原图像素，用于替代手工调色；其余图层只叠加光，原图 alpha 不降低。

内置预设：

- `档位1` ~ `档位6`：与旧版 `postfx_title.py --level 1..6` 的输出逐像素一致。
- `组合·流光`、`组合·仙气`、`组合·火焰`、`组合·雷电`、`组合·冰雪`、`组合·赛博`：可直接试用的效果组合。

新建预设默认 `edge: 0`（不做四周渐隐），避免宽光圈、神光被画布边缘切成方框。内置档位显式使用 14 像素渐隐，以保持旧版结果不变。

## 快速开始

需要 Git Bash、Go 1.25+ 和 Node.js。

```bash
git clone git@github.com:skyispainted/postfx-studio.git
cd postfx-studio
./build.sh
```

构建生成：

- `web/engine.js`：打包好的 wasm 引擎，页面直接加载。
- `bin/postfx.exe`：命令行渲染器。

然后直接用 Chrome 或 Edge 打开 `web/index.html`。`file://` 方式可用；也可以起一个静态服务器：

```bash
python -m http.server 8000 --directory web
```

访问 `http://localhost:8000/`。

页面操作：

1. 「打开序列…」选择装有序列帧 PNG 的文件夹，或把文件夹拖进预览区。
2. 左侧添加图层，拖动排序；点击图层调参数。
3. 在「预设设置」里调整随机方式、随机种子、边缘渐隐和主题色。
4. 「另存为…」保存预设；「导出帧」输出整段结果。

PNG 按文件名中的数字自然排序，以 `_` 开头的文件会被忽略。

## 预设 JSON

```json
{
  "name": "emerald",
  "seed": 7,
  "rng": "layer",
  "edge": 0,
  "tint": "auto",
  "layers": [
    {
      "id": "sweep",
      "type": "sweep",
      "enabled": true,
      "seed": 123,
      "params": { "strength": 0.7 }
    }
  ]
}
```

- `rng: "layer"`：每个图层有独立的随机流。增删、排序图层不会改变其他图层的粒子位置。新建预设默认使用。
- `rng: "shared"`：所有图层共用一个随机流，与旧版行为一致。内置档位使用。
- 未填写的参数取该图层类型的默认值。
- 用 `bin/postfx.exe layers` 查看全部图层类型、参数范围与默认值。

## 命令行

```bash
bin/postfx.exe render -preset 档位4 -o out_dir src_dir
bin/postfx.exe render -preset my-preset.json -files-from frames.txt -o out_dir
bin/postfx.exe presets
bin/postfx.exe preset 档位4
bin/postfx.exe layers
bin/postfx.exe compare dir_a dir_b
```

`make_asset.py` 接入方式：

```bash
python make_asset.py input.mp4 output --postfx-preset 档位4
```

或在 `config.yaml` 设置：

```yaml
postfx:
  preset: 档位4
  studio: E:\projects\postfx\bin\postfx.exe
```

输出到序列目录下的 `postfx_<预设名>/`。`--postfx-level 1..6` 保留原行为，与 `--postfx-preset` 二选一。

## 开发

核心目录：

```text
engine/                 渲染引擎（图层、预设、随机数、图像处理）
  layers.go             基础光效
  light_extra.go        新光效、粒子、特殊
  recolor.go            调色类图层
  presets/              内置预设 JSON
cmd/postfx/             命令行入口
cmd/wasm/               WebAssembly 入口
web/                    页面（index.html、app.js、style.css）
tools/                  构建、发布、校验脚本
```

新增图层：实现 `Prepare` / `Render`（叠光）或 `RecolorPrepare` / `Apply`（改像素），在 `init()` 中注册参数表，页面会自动生成控件。每帧渲染只能依赖 `t = i/N`，且效果必须对 `t` 周期为 1，循环才能无缝。

## 校验

```bash
go test ./engine
GOOS=js GOARCH=wasm go vet ./cmd/wasm

# 与 numpy/scipy 的数值一致性（需要 Python + numpy/scipy + Pillow）
python tools/make_numpy_ref.py tmp/ref
PFX_REF=tmp/ref go test ./engine -run Numpy

# 用任一序列和参考结果做逐像素对比
tools/check_equivalence.sh <src_dir> <reference_dir> <level>
```

`go test ./engine` 覆盖：

- 每个图层首尾帧一致（循环无缝）。
- 叠光图层 alpha 只增不减。
- 全图层叠加后 alpha 不降低。
- `rng: "layer"` 下图层之间随机独立。
- 内置预设可解析。
- `Exp32`、高斯模糊和随机数与 numpy/scipy 的参考值逐位一致。

## 发布到 GitHub Pages

页面已经发布在 `gh-pages` 分支。更新：

```bash
tools/deploy_pages.sh git@github.com:skyispainted/postfx-studio.git
```

脚本只推送页面所需的 `index.html`、`app.js`、`style.css`、`engine.js` 和 `.nojekyll`，不会把源码或本地素材推到 Pages 分支。

## 隐私与素材说明

- 页面没有后端，也不会把用户选择的图片上传到任何服务器。
- 仓库不包含任何游戏素材、序列帧或商业字体。
- 预设只保存参数，不包含原始图片。
- 导出操作只写入用户主动选择的目录，或在无写权限时下载 ZIP。

## 许可

本项目采用 **源码可见、非商业许可**，详见 [LICENSE](LICENSE)。未经书面许可，不得将本项目或其修改版本用于商业产品、再分发或转售。

第三方组件许可见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

## 免责声明

本软件按“现状”提供，不附带任何明示或暗示担保。使用本工具处理素材前，请确认你拥有相应素材的使用权。作者不对因使用本软件造成的素材损失、法律风险或商业损失承担责任。
