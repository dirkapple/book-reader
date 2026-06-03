# 本地小说阅读器

单文件 HTML + 轻量本地服务器。免授权读本地 txt，进度自动同步到本地 JSON。

## 文件清单

把以下文件放在**同一目录**：

```
reader/
├── reader-server          # 服务进程（macOS/Linux）
│  或 reader-server.exe    # （Windows）
├── reader.html            # 前端页面
├── books/                 # 把 txt 文件放这里
│   ├── 小说A.txt
│   └── 小说B.txt
└── reader.json            # 自动生成，存配置和进度
```

## 用法

### macOS / Linux

```bash
# 1. 双击 reader-server（或在终端执行）
./reader-server

# 2. 浏览器打开
open http://127.0.0.1:7891/
```

### Windows

1. 双击 `reader-server-windows-amd64.exe`
2. 浏览器访问 `http://127.0.0.1:7891/`

### 改端口或目录

```bash
./reader-server --port 8080 --dir /path/to/books-parent
```

## 平台二进制

`dist/` 下：

- `reader-server-darwin-arm64`  — Mac (Apple Silicon)
- `reader-server-darwin-amd64`  — Mac (Intel)
- `reader-server-linux-amd64`   — Linux
- `reader-server-windows-amd64.exe` — Windows

按你的平台选一个，重命名为 `reader-server`（Windows 保留 .exe）放到目录里。

## 停止服务

阅读页设置面板 → 「停止服务」按钮。或终端 Ctrl+C。

## 重新构建

需要 Go 1.21+：

```bash
cd server
./build.sh
```

## macOS 首次双击的坑

如果 Gatekeeper 弹「无法验证开发者」：

```bash
xattr -d com.apple.quarantine ./reader-server
```

或右键 → 打开 → 同意。
