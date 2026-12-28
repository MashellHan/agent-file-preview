# agent-file-preview

[English](./README.md) | 简体中文

一款终端 TUI 工具，让你无需离开终端即可实时预览 Claude Code（及其他 AI 编程 Agent）生成的文件。

## 功能特性

- 双栏 TUI：左侧文件列表（30%）+ 右侧实时预览（70%）
- 支持 25+ 种编程语言语法高亮（基于 chroma）
- Markdown 终端排版渲染（基于 glamour）
- 目录树视图
- 二进制文件十六进制转储与 MIME 类型识别
- 图片元数据展示
- 集成 Claude Code Hook，自动追踪新写入或修改的文件
- 模糊搜索过滤（`/`）
- 类 Vim 的全键盘导航
- 原子文件写入 + 基于 flock 的并发安全保护

## 安装

### 从源码安装

```bash
go install github.com/MashellHan/agent-file-preview@latest
```

### 本地构建

```bash
git clone https://github.com/MashellHan/agent-file-preview.git
cd agent-file-preview
make build
```

## 使用方式

### 手动添加追踪文件

```bash
agent-file-preview add path/to/file.md
agent-file-preview add path/to/directory/
```

### 启动 TUI

```bash
agent-file-preview
```

### 其他命令

```bash
agent-file-preview list     # 列出已追踪的文件
agent-file-preview clear    # 清空所有已追踪的文件
agent-file-preview version  # 显示版本信息
```

### 集成 Claude Code Hook

将以下配置添加到 `~/.claude/settings.json`，即可自动追踪 Claude Code 写入和编辑的文件：

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Write",
        "hooks": [
          {
            "type": "command",
            "command": "agent-file-preview add \"$TOOL_INPUT_FILE_PATH\""
          }
        ]
      },
      {
        "matcher": "Edit",
        "hooks": [
          {
            "type": "command",
            "command": "agent-file-preview add \"$TOOL_INPUT_FILE_PATH\""
          }
        ]
      }
    ]
  }
}
```

## 快捷键

| 按键 | 操作 |
|-----|--------|
| `j` / `k` | 上下移动 |
| `Enter` | 选中文件预览 |
| `Tab` | 在左右两栏间切换焦点 |
| `o` | 用系统默认应用打开文件 |
| `c` | 复制文件路径到剪贴板 |
| `d` | 查看目录树 |
| `/` | 过滤文件 |
| `r` | 刷新文件列表 |
| `q` | 退出 |

### 预览栏快捷键

| 按键 | 操作 |
|-----|--------|
| `j` / `k` | 上下滚动 |
| `g` / `G` | 跳到顶部 / 底部 |
| `d` / `u` | 向下 / 向上翻页 |
| `Esc` | 返回文件列表 |

## 项目结构

```
agent-file-preview/
├── main.go                    # CLI 入口
├── internal/
│   ├── config/                # 数据目录路径配置
│   ├── tracker/               # 带 flock 锁的 JSON 文件追踪器
│   ├── preview/               # 可插拔预览渲染器
│   │   ├── detect.go          # 文件类型识别
│   │   ├── renderer.go        # 渲染器接口与缓存
│   │   ├── markdown.go        # glamour Markdown 渲染
│   │   ├── code.go            # chroma 语法高亮
│   │   ├── plaintext.go       # 带行号的纯文本渲染
│   │   ├── directory.go       # 目录树视图
│   │   ├── image.go           # 图片元数据
│   │   └── binary.go          # 十六进制转储
│   └── ui/                    # Bubble Tea TUI
│       ├── model.go           # 根模型
│       ├── filelist.go        # 左侧文件列表栏
│       ├── preview_pane.go    # 右侧预览栏
│       └── ...
└── scripts/
    └── install-hook.sh        # Hook 安装脚本
```

## 本地开发

```bash
make test      # 启用竞态检测运行测试
make build     # 构建二进制文件
make install   # 安装到 $GOPATH/bin
```

## 许可

MIT License —— 详见 [LICENSE](LICENSE)。
