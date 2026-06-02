# 本地 txt 阅读器 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 构建一个单文件 HTML 本地 txt 阅读器，模仿起点中文网阅读页视觉风格，通过 File System Access API 打开本地目录、列出 txt、按章节阅读、自动保存进度。

**Architecture:** 单个 `reader.html`，CSS/JS 全部 inline；三视图（欢迎 / 书目 / 阅读）+ 两覆盖层（目录 / 设置）通过切 `display` 显示；纯前端，无构建工具、无服务器、无第三方库。

**Tech Stack:** HTML5、CSS3（CSS 变量）、原生 JS（File System Access API、TextDecoder、localStorage）。仅 Chromium 系浏览器。

设计文档：`docs/superpowers/specs/2026-06-02-local-txt-reader-design.md`

---

## File Structure

```
reader/
├── reader.html                          # 应用本体（HTML + inline CSS + inline JS）
├── docs/superpowers/
│   ├── specs/2026-06-02-local-txt-reader-design.md
│   └── plans/2026-06-02-local-txt-reader.md   # 本文件
└── fixtures/
    ├── utf8-chinese-num.txt             # UTF-8 + 中文数字章节
    ├── gbk-arabic-num.txt               # GBK + 阿拉伯数字章节
    └── no-chapter.txt                   # 无章节，退化为单章
```

`reader.html` 中 JS 部分按注释分块（非真模块）：

| 段 | 职责 |
|---|---|
| `// === storage ===` | localStorage 读写：settings / recent / progress |
| `// === decode ===`  | UTF-8 → GBK 编码检测 |
| `// === parse ===`   | 章节正则解析 |
| `// === views ===`   | 视图切换 + 渲染 |
| `// === events ===`  | 按钮 + 键盘绑定 + 启动入口 |

---

## Task 1: 创建项目骨架 + HTML 框架

**Files:**
- Create: `reader.html`

- [ ] **Step 1: 创建 reader.html 骨架（仅 HTML 结构，CSS/JS 后续任务填入）**

```html
<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <title>本地小说阅读器</title>
  <style>
    /* === CSS placeholder, filled in Task 2 === */
  </style>
</head>
<body>
  <!-- 欢迎页 -->
  <section id="view-welcome" class="view">
    <div class="welcome-box">
      <h1>本地小说阅读器</h1>
      <button id="btn-open-dir" class="primary-btn">打开文件夹</button>
      <div id="recent-list" class="recent-list"></div>
    </div>
  </section>

  <!-- 书目页 -->
  <section id="view-library" class="view" hidden>
    <header class="library-header">
      <span id="library-dir-name"></span>
      <a href="#" id="link-change-dir">换个目录</a>
    </header>
    <ul id="library-list" class="library-list"></ul>
  </section>

  <!-- 阅读页 -->
  <section id="view-reader" class="view" hidden>
    <nav class="breadcrumb">
      <span>首页</span> ›
      <span id="bc-book"></span> ›
      <span id="bc-chapter"></span>
    </nav>
    <article id="reader-content" class="reader-content"></article>
    <div class="chapter-nav">
      <button id="btn-prev-chapter">上一章</button>
      <button id="btn-next-chapter">下一章</button>
    </div>
    <div class="toolbar">
      <button id="btn-toc"      class="tool-btn">📖<br>目录</button>
      <button id="btn-settings" class="tool-btn">⚙<br>设置</button>
      <button id="btn-switch"   class="tool-btn">🔄<br>换书</button>
    </div>
    <div id="error-banner" class="error-banner" hidden></div>
  </section>

  <!-- 目录覆盖层 -->
  <div id="toc-overlay" class="overlay" hidden>
    <div class="overlay-card">
      <header>
        <span id="toc-book-name"></span>
        <button id="btn-toc-close" class="icon-btn">×</button>
      </header>
      <ul id="toc-list"></ul>
    </div>
  </div>

  <!-- 设置面板 -->
  <div id="settings-popover" class="popover" hidden>
    <header>
      <span>阅读设置</span>
      <button id="btn-settings-close" class="icon-btn">×</button>
    </header>
    <div class="setting-row">
      <label>字号</label>
      <div id="setting-font-size" class="seg-group" data-key="fontSize">
        <button data-value="14">14</button>
        <button data-value="16">16</button>
        <button data-value="18">18</button>
        <button data-value="20">20</button>
        <button data-value="22">22</button>
      </div>
    </div>
    <div class="setting-row">
      <label>行距</label>
      <div id="setting-line-height" class="seg-group" data-key="lineHeight">
        <button data-value="1.6">1.6</button>
        <button data-value="1.8">1.8</button>
        <button data-value="2.0">2.0</button>
      </div>
    </div>
    <div class="setting-row">
      <label>宽度</label>
      <div id="setting-max-width" class="seg-group" data-key="maxWidth">
        <button data-value="640">窄</button>
        <button data-value="720">中</button>
        <button data-value="880">宽</button>
      </div>
    </div>
  </div>

  <script>
    /* === JS placeholder, filled in Tasks 3-10 === */
  </script>
</body>
</html>
```

- [ ] **Step 2: 浏览器手工验证骨架可加载**

在 Chrome 中 `file:///` 打开 `reader.html`，应看到：
- 「本地小说阅读器」标题
- 「打开文件夹」按钮（裸样式，正常）
- 无 JS 报错（DevTools Console 空）

预期：骨架可见，按钮无反应（JS 还没写）。

- [ ] **Step 3: 提交**

由于项目尚未 git init，先初始化：

```bash
cd /Users/bofeng.li/work/python-projects/reader
git init
git add reader.html docs/
git commit -m "feat: scaffold reader.html with three views and overlays"
```

---

## Task 2: CSS 样式（米色主题 + 三视图 + 工具栏 + 覆盖层）

**Files:**
- Modify: `reader.html`（替换 `<style>` 内的 placeholder）

- [ ] **Step 1: 写入完整 CSS**

将 `<style>` 标签内容替换为：

```css
:root {
  --bg: #f4ecd8;
  --text: #333;
  --title: #222;
  --muted: #888;
  --accent: #c0392b;
  --card-bg: #fff;
  --card-shadow: 0 2px 6px rgba(0,0,0,0.08);
  --font-size: 18px;
  --line-height: 1.8;
  --max-width: 720px;
}
* { box-sizing: border-box; }
html, body {
  margin: 0; padding: 0;
  background: var(--bg);
  color: var(--text);
  font-family: "Source Han Serif SC", "Songti SC", "STSong", serif;
}
button { font-family: inherit; cursor: pointer; }
.view { min-height: 100vh; }

/* --- 欢迎页 --- */
#view-welcome { display: flex; align-items: center; justify-content: center; }
.welcome-box  { text-align: center; padding: 40px; }
.welcome-box h1 { font-size: 32px; color: var(--title); margin-bottom: 32px; }
.primary-btn {
  background: var(--accent); color: #fff; border: none;
  padding: 12px 32px; border-radius: 6px; font-size: 16px;
}
.primary-btn:hover { opacity: 0.9; }
.recent-list { margin-top: 32px; text-align: left; max-width: 400px; }
.recent-list .recent-item {
  padding: 8px 12px; border-bottom: 1px solid #ddd;
  cursor: pointer; color: var(--text);
}
.recent-list .recent-item:hover { background: rgba(0,0,0,0.04); }
.recent-list .recent-meta { color: var(--muted); font-size: 13px; }

/* --- 书目页 --- */
.library-header {
  padding: 20px 40px; display: flex; justify-content: space-between;
  align-items: center; border-bottom: 1px solid #ddd;
}
.library-header a { color: var(--accent); text-decoration: none; }
.library-list {
  list-style: none; padding: 20px 40px; margin: 0;
  display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}
.library-list li {
  background: var(--card-bg); padding: 20px; border-radius: 8px;
  box-shadow: var(--card-shadow); cursor: pointer;
}
.library-list li:hover { transform: translateY(-2px); transition: transform 0.15s; }
.library-list .book-title    { font-size: 18px; color: var(--title); font-weight: bold; }
.library-list .book-progress { color: var(--muted); font-size: 13px; margin-top: 8px; }

/* --- 阅读页 --- */
.breadcrumb {
  padding: 16px 40px; color: var(--muted); font-size: 14px;
  border-bottom: 1px solid #ddd;
}
.breadcrumb #bc-book, .breadcrumb #bc-chapter { color: var(--muted); }
.reader-content {
  max-width: var(--max-width);
  margin: 0 auto;
  padding: 40px 60px;
  font-size: var(--font-size);
  line-height: var(--line-height);
}
.reader-content h1 {
  font-size: 1.6em; color: var(--title);
  text-align: center; margin: 0 0 32px;
}
.reader-content p { text-indent: 2em; margin: 0 0 1em; }
.chapter-nav {
  display: flex; justify-content: space-between;
  max-width: var(--max-width); margin: 0 auto 60px;
  padding: 0 60px;
}
.chapter-nav button {
  background: var(--card-bg); border: 1px solid #ccc;
  padding: 8px 24px; border-radius: 4px;
}
.chapter-nav button:disabled { opacity: 0.4; cursor: not-allowed; }

/* --- 右侧工具栏 --- */
.toolbar {
  position: fixed; right: 20px; top: 50%;
  transform: translateY(-50%);
  display: flex; flex-direction: column; gap: 8px;
}
.tool-btn {
  width: 54px; height: 54px;
  background: var(--card-bg); border: none; border-radius: 8px;
  box-shadow: var(--card-shadow);
  font-size: 11px; color: var(--text); line-height: 1.3;
}
.tool-btn:hover { background: #fafafa; }

/* --- 错误条 --- */
.error-banner {
  position: fixed; top: 0; left: 0; right: 0;
  background: #fdecea; color: #b00; padding: 8px 16px; text-align: center;
  font-size: 13px;
}

/* --- 目录覆盖层 --- */
.overlay {
  position: fixed; inset: 0;
  background: rgba(0,0,0,0.5);
  display: flex; align-items: center; justify-content: center;
  z-index: 100;
}
.overlay-card {
  background: var(--card-bg); width: 90%; max-width: 600px;
  max-height: 80vh; border-radius: 8px;
  display: flex; flex-direction: column;
}
.overlay-card > header {
  padding: 16px 20px; border-bottom: 1px solid #eee;
  display: flex; justify-content: space-between; align-items: center;
  font-weight: bold;
}
.overlay-card ul {
  list-style: none; margin: 0; padding: 0;
  overflow-y: auto; flex: 1;
}
.overlay-card li {
  padding: 12px 20px; cursor: pointer; border-bottom: 1px solid #f5f5f5;
}
.overlay-card li:hover    { background: #fafafa; }
.overlay-card li.current  { font-weight: bold; border-left: 3px solid var(--accent); }
.icon-btn {
  background: none; border: none; font-size: 24px; color: var(--muted);
}

/* --- 设置面板 --- */
.popover {
  position: fixed; right: 90px; top: 50%;
  transform: translateY(-50%);
  background: var(--card-bg); border-radius: 8px;
  box-shadow: var(--card-shadow); padding: 16px;
  width: 280px; z-index: 100;
}
.popover > header {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 12px; font-weight: bold;
}
.setting-row {
  display: flex; align-items: center; margin: 12px 0;
}
.setting-row label { width: 50px; color: var(--muted); font-size: 14px; }
.seg-group { display: flex; gap: 4px; }
.seg-group button {
  background: #f5f5f5; border: 1px solid #ddd;
  padding: 4px 10px; border-radius: 4px; font-size: 13px;
}
.seg-group button.active {
  background: var(--accent); color: #fff; border-color: var(--accent);
}
```

- [ ] **Step 2: 浏览器手工验证样式**

刷新 `reader.html`，应看到：
- 米色背景 `#f4ecd8`
- 居中的「本地小说阅读器」+ 红色「打开文件夹」按钮
- 无 Console 错误

- [ ] **Step 3: 提交**

```bash
git add reader.html
git commit -m "feat: add CSS for views, toolbar, overlay, settings"
```

---

## Task 3: storage 段（localStorage 读写）

**Files:**
- Modify: `reader.html`（在 `<script>` 内追加）

- [ ] **Step 1: 写入 storage 段**

替换 `<script>` placeholder，开头写入：

```javascript
// === storage ===
const DEFAULT_SETTINGS = { fontSize: 18, lineHeight: 1.8, maxWidth: 720 };

function loadSettings() {
  try {
    const raw = localStorage.getItem("settings");
    if (!raw) return { ...DEFAULT_SETTINGS };
    return { ...DEFAULT_SETTINGS, ...JSON.parse(raw) };
  } catch { return { ...DEFAULT_SETTINGS }; }
}
function saveSettings(s) {
  localStorage.setItem("settings", JSON.stringify(s));
}

function loadRecent() {
  try { return JSON.parse(localStorage.getItem("recent") || "[]"); }
  catch { return []; }
}
function pushRecent(dir, file) {
  let r = loadRecent().filter(x => !(x.dir === dir && x.file === file));
  r.unshift({ dir, file, lastOpenedAt: Date.now() });
  r = r.slice(0, 10);
  localStorage.setItem("recent", JSON.stringify(r));
}

function progressKey(dir, file) { return `progress:${dir}/${file}`; }
function loadProgress(dir, file) {
  const v = localStorage.getItem(progressKey(dir, file));
  return v == null ? 0 : parseInt(v, 10) || 0;
}
function saveProgress(dir, file, chapterIndex) {
  localStorage.setItem(progressKey(dir, file), String(chapterIndex));
}
```

- [ ] **Step 2: DevTools 验证**

在 Chrome DevTools Console 中执行：

```javascript
saveSettings({ fontSize: 22, lineHeight: 2.0, maxWidth: 880 });
console.log(loadSettings());
// 期望：{fontSize: 22, lineHeight: 2, maxWidth: 880}

pushRecent("我的小说", "测试.txt");
console.log(loadRecent());
// 期望：[{dir:"我的小说", file:"测试.txt", lastOpenedAt: <ts>}]

saveProgress("我的小说", "测试.txt", 5);
console.log(loadProgress("我的小说", "测试.txt"));
// 期望：5
```

清理：`localStorage.clear()`

- [ ] **Step 3: 提交**

```bash
git add reader.html
git commit -m "feat: add storage module (settings/recent/progress)"
```

---

## Task 4: decode 段（UTF-8 / GBK 自动检测）

**Files:**
- Modify: `reader.html`（在 `<script>` storage 段后追加）

- [ ] **Step 1: 写入 decode 段**

```javascript
// === decode ===
function decodeBuffer(buf) {
  // 先试 UTF-8
  const utf8 = new TextDecoder("utf-8", { fatal: false }).decode(buf);
  const replaceCount = (utf8.match(/�/g) || []).length;
  const ratio = utf8.length ? replaceCount / utf8.length : 0;
  if (ratio < 0.01) return { text: utf8, encoding: "utf-8", suspicious: false };

  // 回退 GBK
  try {
    const gbk = new TextDecoder("gbk").decode(buf);
    const gbkReplaceCount = (gbk.match(/�/g) || []).length;
    const gbkRatio = gbk.length ? gbkReplaceCount / gbk.length : 0;
    if (gbkRatio < 0.01) return { text: gbk, encoding: "gbk", suspicious: false };
    return { text: gbk, encoding: "gbk", suspicious: true };
  } catch {
    return { text: utf8, encoding: "utf-8", suspicious: true };
  }
}
```

- [ ] **Step 2: DevTools 手工验证**

在 Console 执行：

```javascript
// UTF-8 测试
const utf8Bytes = new TextEncoder().encode("第一章 你好");
console.log(decodeBuffer(utf8Bytes.buffer));
// 期望：{text: "第一章 你好", encoding: "utf-8", suspicious: false}

// GBK 测试（D5 C2 = 章, BB B5 = 何 等，构造一段 GBK 字节流）
// 直接构造 GBK 字节：'第一章' GBK 编码
const gbkBytes = new Uint8Array([0xb5, 0xda, 0xd2, 0xbb, 0xd5, 0xc2]);  // "第一章"
console.log(decodeBuffer(gbkBytes.buffer));
// 期望：{text: "第一章", encoding: "gbk", suspicious: false}
```

- [ ] **Step 3: 提交**

```bash
git add reader.html
git commit -m "feat: add UTF-8/GBK encoding auto-detection"
```

---

## Task 5: parse 段（章节正则解析）

**Files:**
- Modify: `reader.html`（在 `<script>` decode 段后追加）

- [ ] **Step 1: 写入 parse 段**

```javascript
// === parse ===
const CHAPTER_RE = /^\s*第[一二三四五六七八九十百千万零〇0-9]+章[\s\S]{0,30}?$/;

function parseChapters(text, fallbackTitle) {
  const lines = text.split(/\r?\n/);
  const chapters = [];
  let current = null;

  for (const line of lines) {
    if (CHAPTER_RE.test(line)) {
      if (current) chapters.push(current);
      current = { index: chapters.length, title: line.trim(), contentLines: [] };
    } else if (current) {
      current.contentLines.push(line);
    }
    // 标题前的内容丢弃（前言一般极少）
  }
  if (current) chapters.push(current);

  if (chapters.length === 0) {
    return [{
      index: 0,
      title: fallbackTitle,
      content: text.trim(),
    }];
  }
  return chapters.map(c => ({
    index: c.index,
    title: c.title,
    content: c.contentLines.join("\n").trim(),
  }));
}
```

- [ ] **Step 2: DevTools 手工验证**

```javascript
const sample = `第一章 开端
内容A段一
内容A段二

第二章 进展
内容B段一`;
console.log(parseChapters(sample, "测试"));
// 期望：[
//   {index:0, title:"第一章 开端", content:"内容A段一\n内容A段二\n"},
//   {index:1, title:"第二章 进展", content:"内容B段一"}
// ]

console.log(parseChapters("一段无章节的文字", "fallback标题"));
// 期望：[{index:0, title:"fallback标题", content:"一段无章节的文字"}]

const arabic = `第1章 开端
A
第32章 连环计
B`;
console.log(parseChapters(arabic, "x"));
// 期望：两章，title 分别为「第1章 开端」「第32章 连环计」
```

- [ ] **Step 3: 提交**

```bash
git add reader.html
git commit -m "feat: add chapter parser supporting CN/arabic numerals"
```

---

## Task 6: views 段（视图切换 + 章节渲染 + 设置应用）

**Files:**
- Modify: `reader.html`（在 `<script>` parse 段后追加）

- [ ] **Step 1: 写入 views 段**

```javascript
// === views ===
const state = {
  dirHandle: null,    // FileSystemDirectoryHandle 或 null
  dirName: "",
  files: [],          // [{name, handle}]
  currentBook: null,  // {dirName, fileName, chapters:[], index:0}
};

function showView(id) {
  for (const v of document.querySelectorAll(".view")) v.hidden = (v.id !== id);
}

function applySettings(s) {
  const root = document.documentElement;
  root.style.setProperty("--font-size", s.fontSize + "px");
  root.style.setProperty("--line-height", String(s.lineHeight));
  root.style.setProperty("--max-width", s.maxWidth + "px");
  // 同步设置面板的 active 状态
  for (const group of document.querySelectorAll(".seg-group")) {
    const key = group.dataset.key;
    const val = String(s[key]);
    for (const b of group.querySelectorAll("button")) {
      b.classList.toggle("active", b.dataset.value === val);
    }
  }
}

function renderWelcome() {
  const recent = loadRecent();
  const box = document.getElementById("recent-list");
  if (recent.length === 0) { box.innerHTML = ""; return; }
  box.innerHTML = "<h3>最近打开</h3>" + recent.map((r, i) =>
    `<div class="recent-item" data-i="${i}">
       <div>${escapeHtml(r.file)}</div>
       <div class="recent-meta">${escapeHtml(r.dir)}</div>
     </div>`
  ).join("");
  for (const el of box.querySelectorAll(".recent-item")) {
    el.addEventListener("click", () => onRecentClick(recent[parseInt(el.dataset.i,10)]));
  }
}

function renderLibrary() {
  document.getElementById("library-dir-name").textContent = state.dirName;
  const ul = document.getElementById("library-list");
  if (state.files.length === 0) {
    ul.innerHTML = "<li>该目录没有 txt 文件</li>";
    return;
  }
  ul.innerHTML = state.files.map((f, i) => {
    const progress = loadProgress(state.dirName, f.name);
    const meta = progress > 0 ? `上次读到第 ${progress + 1} 章` : "尚未阅读";
    return `<li data-i="${i}">
      <div class="book-title">${escapeHtml(f.name.replace(/\.txt$/i, ""))}</div>
      <div class="book-progress">${meta}</div>
    </li>`;
  }).join("");
  for (const li of ul.querySelectorAll("li[data-i]")) {
    li.addEventListener("click", () => openBook(state.files[parseInt(li.dataset.i,10)]));
  }
}

function renderReader() {
  const book = state.currentBook;
  const ch = book.chapters[book.index];
  document.getElementById("bc-book").textContent = book.fileName.replace(/\.txt$/i, "");
  document.getElementById("bc-chapter").textContent = ch.title;

  const html = [`<h1>${escapeHtml(ch.title)}</h1>`];
  for (const para of ch.content.split(/\n+/)) {
    const t = para.trim();
    if (t) html.push(`<p>${escapeHtml(t)}</p>`);
  }
  document.getElementById("reader-content").innerHTML = html.join("");
  window.scrollTo(0, 0);

  document.getElementById("btn-prev-chapter").disabled = (book.index === 0);
  document.getElementById("btn-next-chapter").disabled = (book.index === book.chapters.length - 1);
}

function goToChapter(idx) {
  const book = state.currentBook;
  if (idx < 0 || idx >= book.chapters.length) return;
  book.index = idx;
  saveProgress(book.dirName, book.fileName, idx);
  renderReader();
}

function escapeHtml(s) {
  return s.replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"})[c]);
}

function showError(msg) {
  const el = document.getElementById("error-banner");
  el.textContent = msg;
  el.hidden = false;
  setTimeout(() => { el.hidden = true; }, 5000);
}
```

- [ ] **Step 2: DevTools 手工验证视图切换**

```javascript
showView("view-library");        // 应只显示书目页（空）
showView("view-reader");         // 应只显示阅读页（空）
showView("view-welcome");        // 回欢迎页

applySettings({fontSize: 22, lineHeight: 2.0, maxWidth: 880});
// 检查 <html style>: --font-size:22px; --line-height:2; --max-width:880px
```

- [ ] **Step 3: 提交**

```bash
git add reader.html
git commit -m "feat: add view switching, rendering, settings application"
```

---

## Task 7: 打开目录 + 文件读取（连接 storage/decode/parse/views）

**Files:**
- Modify: `reader.html`（在 `<script>` views 段后追加）

- [ ] **Step 1: 写入目录/文件打开逻辑**

```javascript
// === directory & file opening ===
async function openDirectory() {
  let handle;
  try {
    handle = await window.showDirectoryPicker();
  } catch (e) {
    if (e.name === "AbortError") return;
    showError("无法打开目录：" + e.message);
    return;
  }
  state.dirHandle = handle;
  state.dirName = handle.name;
  state.files = [];
  for await (const entry of handle.values()) {
    if (entry.kind === "file" && /\.txt$/i.test(entry.name)) {
      state.files.push({ name: entry.name, handle: entry });
    }
  }
  state.files.sort((a, b) => a.name.localeCompare(b.name, "zh"));
  renderLibrary();
  showView("view-library");
}

async function openBook(fileEntry) {
  let file;
  try {
    file = await fileEntry.handle.getFile();
  } catch (e) {
    showError("文件读取失败：" + e.message);
    return;
  }
  const buf = await file.arrayBuffer();
  const { text, suspicious } = decodeBuffer(buf);
  if (suspicious) showError("可能编码异常，文字或有乱码");
  const fallbackTitle = fileEntry.name.replace(/\.txt$/i, "");
  const chapters = parseChapters(text, fallbackTitle);
  const startIndex = Math.min(loadProgress(state.dirName, fileEntry.name), chapters.length - 1);
  state.currentBook = {
    dirName: state.dirName,
    fileName: fileEntry.name,
    chapters,
    index: Math.max(0, startIndex),
  };
  pushRecent(state.dirName, fileEntry.name);
  renderReader();
  showView("view-reader");
}

async function onRecentClick(rec) {
  // 没有目录句柄 → 引导用户重新选目录
  if (!state.dirHandle || state.dirName !== rec.dir) {
    await openDirectory();
    if (!state.dirHandle || state.dirName !== rec.dir) {
      // 用户选了别的目录或取消
      return;
    }
  }
  const f = state.files.find(x => x.name === rec.file);
  if (!f) {
    showError(`目录中找不到 ${rec.file}`);
    return;
  }
  openBook(f);
}
```

- [ ] **Step 2: 准备 fixture txt 文件**

```bash
mkdir -p /Users/bofeng.li/work/python-projects/reader/fixtures
```

写 `fixtures/utf8-chinese-num.txt`（UTF-8 + 中文数字章节，至少 3 章）：

```
第一章 开端
这是第一章的内容。
第二段也在这里。

第二章 发展
第二章正文。

第三章 高潮
第三章正文。
```

写 `fixtures/no-chapter.txt`（无章节标记）：

```
这是一段没有任何章节标记的文字。
第二段。
第三段，应当全部归入「单章」。
```

GBK fixture 用 `iconv` 生成：

```bash
cat > /tmp/gbk-src.txt <<'EOF'
第1章 开端
阿拉伯数字标题。
第32章 连环计
GBK 编码内容。
EOF
iconv -f UTF-8 -t GBK /tmp/gbk-src.txt > /Users/bofeng.li/work/python-projects/reader/fixtures/gbk-arabic-num.txt
file /Users/bofeng.li/work/python-projects/reader/fixtures/gbk-arabic-num.txt
# 期望输出包含 ISO-8859 或 Non-ISO 字样（确认非 UTF-8）
```

- [ ] **Step 3: 手工浏览器验证（需先做 Task 8 才能点按钮，此处先验证 DevTools 调用）**

DevTools Console 执行：

```javascript
await openDirectory();   // 选 fixtures 目录
// 期望：视图切到 library，列出 3 个 txt
```

如果还没绑定按钮，Task 8 完成后再做完整 e2e。

- [ ] **Step 4: 提交**

```bash
git add reader.html fixtures/
git commit -m "feat: wire openDirectory/openBook + add test fixtures"
```

---

## Task 8: events 段（按钮 + 键盘绑定 + 启动）

**Files:**
- Modify: `reader.html`（在 `<script>` 末尾追加）

- [ ] **Step 1: 写入 events 段**

```javascript
// === events ===
function bindEvents() {
  document.getElementById("btn-open-dir").addEventListener("click", openDirectory);
  document.getElementById("link-change-dir").addEventListener("click", e => {
    e.preventDefault(); openDirectory();
  });
  document.getElementById("btn-switch").addEventListener("click", openDirectory);

  document.getElementById("btn-prev-chapter").addEventListener("click",
    () => goToChapter(state.currentBook.index - 1));
  document.getElementById("btn-next-chapter").addEventListener("click",
    () => goToChapter(state.currentBook.index + 1));

  document.getElementById("btn-toc").addEventListener("click", openToc);
  document.getElementById("btn-toc-close").addEventListener("click", closeToc);

  document.getElementById("btn-settings").addEventListener("click", toggleSettings);
  document.getElementById("btn-settings-close").addEventListener("click", () => {
    document.getElementById("settings-popover").hidden = true;
  });

  // 设置面板分段按钮
  for (const group of document.querySelectorAll(".seg-group")) {
    group.addEventListener("click", e => {
      const btn = e.target.closest("button[data-value]");
      if (!btn) return;
      const key = group.dataset.key;
      const raw = btn.dataset.value;
      const val = (key === "lineHeight") ? parseFloat(raw) : parseInt(raw, 10);
      const s = loadSettings();
      s[key] = val;
      saveSettings(s);
      applySettings(s);
    });
  }

  // 键盘
  document.addEventListener("keydown", e => {
    if (e.key === "Escape") {
      document.getElementById("toc-overlay").hidden = true;
      document.getElementById("settings-popover").hidden = true;
      return;
    }
    if (!state.currentBook) return;
    if (document.getElementById("view-reader").hidden) return;
    if (e.key === "ArrowLeft")  goToChapter(state.currentBook.index - 1);
    if (e.key === "ArrowRight") goToChapter(state.currentBook.index + 1);
  });
}

function openToc() {
  const book = state.currentBook;
  if (!book) return;
  document.getElementById("toc-book-name").textContent =
    book.fileName.replace(/\.txt$/i, "");
  const ul = document.getElementById("toc-list");
  ul.innerHTML = book.chapters.map((c, i) =>
    `<li data-i="${i}" class="${i === book.index ? 'current' : ''}">${escapeHtml(c.title)}</li>`
  ).join("");
  for (const li of ul.querySelectorAll("li")) {
    li.addEventListener("click", () => {
      goToChapter(parseInt(li.dataset.i, 10));
      closeToc();
    });
  }
  document.getElementById("toc-overlay").hidden = false;
}
function closeToc() {
  document.getElementById("toc-overlay").hidden = true;
}

function toggleSettings() {
  const el = document.getElementById("settings-popover");
  el.hidden = !el.hidden;
}

// === startup ===
function init() {
  applySettings(loadSettings());
  renderWelcome();
  bindEvents();
  showView("view-welcome");
}
init();
```

- [ ] **Step 2: 浏览器端到端验证**

刷新 `reader.html`：

1. 点「打开文件夹」→ 选 `fixtures` 目录 → 应进入书目页，列 3 本书
2. 点 `utf8-chinese-num` → 进阅读页，正文显示「第一章 开端」+ 段落
3. 点右侧📖目录 → 弹出覆盖层，列出三章，当前章节加粗
4. 点「第三章 高潮」→ 关闭覆盖层、跳转到第三章
5. 按 `←` → 回到第二章；按 `→` → 回到第三章
6. 点右侧⚙设置 → 弹出小卡片，改字号到 22 → 正文立即变大
7. 按 `Esc` → 关闭设置面板
8. 点右侧🔄换书 → 弹出目录选择器
9. 取消选择 → 仍停在当前页（无报错）
10. 选同一 `fixtures` 目录 → 重回书目页
11. 点 `no-chapter` → 单章显示，标题为「no-chapter」
12. 回到 `fixtures`，点 `gbk-arabic-num` → 应正确显示中文「第1章 开端」「第32章 连环计」，无乱码
13. 刷新页面 → 欢迎页应列「最近打开」三本书
14. 点最近打开任一本 → 弹目录选择器 → 选 `fixtures` → 自动打开该书并恢复进度

DevTools Console 应无报错。

- [ ] **Step 3: 提交**

```bash
git add reader.html
git commit -m "feat: wire events, keyboard shortcuts, init"
```

---

## Task 9: 验证清单收尾

**Files:** （仅手工验证 + 文档补充）

- [ ] **Step 1: 完整验证清单（设计文档 Testing 段）**

刷新 `reader.html`，逐项打勾：

- [ ] `utf8-chinese-num.txt`：3 章正确分割，无乱码
- [ ] `gbk-arabic-num.txt`：2 章正确分割，无乱码
- [ ] `no-chapter.txt`：退化为单章，标题为「no-chapter」
- [ ] 翻到非首章后刷新页 → 重选目录 → 自动跳回上次章节
- [ ] 改字号即时生效 → 刷新后仍保持
- [ ] 改行距即时生效 → 刷新后仍保持
- [ ] 改最大宽度即时生效 → 刷新后仍保持
- [ ] 目录覆盖层 ESC 可关
- [ ] 设置面板 ESC 可关
- [ ] 左右箭头翻章
- [ ] 首章「上一章」按钮 disabled
- [ ] 末章「下一章」按钮 disabled
- [ ] 「最近打开」点击后能引导重选目录并打开

- [ ] **Step 2: 提交（仅当上一步发现 bug 需要修复时）**

如全部通过，跳过此步。如有修复：

```bash
git add reader.html
git commit -m "fix: <具体问题>"
```

---

## 备注

- 因 File System Access API 仅 Chromium 系支持，Firefox / Safari 打开时点「打开文件夹」会报 `showDirectoryPicker is not a function`——已知限制，不处理。
- 本计划不引入任何包管理 / 构建工具 / 测试框架，所有验证手工进行。
- 单文件最终约 600–700 行，符合设计预期。
