# GitDiff

GitDiff 是一款面向 macOS 和 Windows 的只读 Git 项目阅读器，使用 Wails、Go、Vue 3、TypeScript 和 Monaco Editor。

选择本地 Git 仓库后，左侧按时间展示当前 HEAD 的提交记录。点击一条提交，再选择变更文件，即可查看修改前后的代码。顶部的加号可在同一窗口打开更多仓库。重启后会恢复已打开的仓库列表。

- 在项目目录中选择有未提交变更的文件，可直接用「双栏」或「行内」对比 HEAD 与工作区。未修改的文件直接显示全文。
- 「全文」始终读取当前路径在磁盘上的最新内容，包括从历史提交切换时。切回「双栏」或「行内」即可继续查看原来的差异。
- 支持语法高亮、折叠未修改区域、跳转到上一处或下一处变更。
- 提交历史每页 60 条。首次提交与空树比较，合并提交与第一父提交比较。
- 二进制、非 UTF-8 或单侧超过 2 MiB 的文件显示提示。

## 本地开发

先安装 Git、Go 1.26 或更新版本、Node.js 22.12 或更新的 22.x 版本及 npm，并将 Git 和 Go 的工具目录加入 PATH。macOS 构建需要 Xcode 命令行工具，Windows 运行需要 WebView2 Runtime。

在项目根目录运行以下命令，安装与项目依赖一致的 Wails CLI，然后启动开发窗口。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 dev
```

## 构建和测试

| 命令 | 用途 |
| --- | --- |
| `wails3 package`（macOS） | 生成 `bin/gitdiff.app` |
| `wails3 build GOOS=windows TARGET_ARCH=amd64` | 生成 Windows x64 程序 `bin/gitdiff.exe` |
| `go test ./...` | 运行 Git 仓库读取测试 |
| `go vet ./...` | 检查 Go 代码 |

Wails 构建任务会安装前端依赖、生成 Go 的 TypeScript 绑定并打包界面。运行桌面程序时需要能从 PATH 找到 Git。
