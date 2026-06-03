# reader

一个极简的本地 txt 小说阅读器。前端是一个 HTML 页面，仿起点中文网的阅读视觉；后端是一个 ~6 MB 的 Go 二进制，给本地文件提供 HTTP 访问。

零授权、零依赖、单目录部署。

## 为什么写这个

直接双击 HTML 用 File System Access API 也行，但每次开浏览器都要授权一次目录，跨浏览器/无痕窗口都不通用。所以加了一个轻量本地服务器：浏览器走 `localhost`，免授权读本地文件、写进度。

## 功能

- 自动识别章节（中文/阿拉伯数字「第N章」）
- UTF-8 / GBK 自动识别（解码在后端做）
- 多级目录（books 下可任意嵌套子文件夹）
- 阅读进度按文件路径持久化到 `reader.json`
- 设置：字号 / 标题字号 / 行距 / 阅读宽度 / 字体（黑体/苹方/宋体/楷体）/ 底色 / 纸色
- 章节目录覆盖层、上一章 / 下一章按钮、左右方向键翻页
- 最近阅读列表
- 服务从 reader.html 设置面板可一键停止

## 截图

阅读页（仿起点风格）

```
首页 › 书名 › 第N章 标题
┌─────────────────────────────────────────┐
│                                  ┌──┐   │
│   第32章 连环计                   │目│  │
│                                  │录│  │
│   段落正文……                      ├──┤  │
│                                  │设│  │
│   ……                             │置│  │
│                                  ├──┤  │
│         [上一章]  [下一章]        │书│  │
│                                  │架│  │
└─────────────────────────────────────────┘
```

## 下载

去 [Releases](../../releases) 拿你的平台对应包：

- `reader-darwin-arm64.tar.gz` — macOS Apple Silicon
- `reader-darwin-amd64.tar.gz` — macOS Intel
- `reader-linux-amd64.tar.gz`  — Linux
- `reader-windows-amd64.zip`   — Windows

解压后即得到 `reader-server` / `reader.html` / 空 `books/` 等文件。

## 部署

把以下文件放在**同一目录**：

```
reader/
├── reader-server          # 服务（macOS/Linux）或 reader-server.exe
├── reader.html            # 前端
├── books/                 # 把 txt 放进去，可分子目录
│   ├── 玄幻/xxx.txt
│   └── 都市/yyy.txt
└── reader.json            # 首次启动自动生成
```

## 用法

### macOS / Linux

```bash
./reader-server
open http://127.0.0.1:7891/
```

### Windows

1. 双击 `reader-server-windows-amd64.exe`
2. 浏览器访问 `http://127.0.0.1:7891/`

### 自定义端口或目录

```bash
./reader-server --port 8080 --dir /path/to/some-dir
```

## 平台二进制

构建产物在 `dist/`：

- `reader-server-darwin-arm64` — macOS Apple Silicon
- `reader-server-darwin-amd64` — macOS Intel
- `reader-server-linux-amd64`  — Linux
- `reader-server-windows-amd64.exe` — Windows

挑你的平台，重命名为 `reader-server`（Windows 保留 `.exe`）放到部署目录。

## API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/tree?dir=<rel>` | 列出指定目录的子文件夹和 txt（仅当层） |
| GET | `/api/file/<path>` | 读 txt，返回 `{text, encoding, suspicious}` |
| GET | `/api/config` | 读 reader.json |
| POST | `/api/config` | 写 reader.json |
| POST | `/api/shutdown` | 优雅停止服务 |

所有路径仅监听 `127.0.0.1`。`safeJoin` 防 `../` 越狱。

## 自己构建

需 Go 1.21+：

```bash
cd server
./build.sh
```

四平台二进制会输出到 `../dist/`。

## macOS 首次双击的坑

Gatekeeper 可能拦：

```bash
xattr -d com.apple.quarantine ./reader-server
```

或右键 → 打开 → 同意。

## 字体推荐

设置面板默认「黑体」选项会优先匹配 [思源黑体](https://github.com/adobe-fonts/source-han-sans/releases)。装上能得到和起点网页几乎一致的观感（macOS / Windows 都支持安装系统级 OTF）。没装会回退到苹方 / 微软雅黑。

## 协议

MIT
