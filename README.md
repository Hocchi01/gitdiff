# GitDiff

GitDiff 是一款面向 macOS 和 Windows 的 Git 项目阅读与推送工具，使用 Wails、Go、Vue 3、TypeScript 和 Monaco Editor。

选择本地 Git 仓库后，左侧按时间展示当前 HEAD 的提交记录。点击一条提交，再选择变更文件，即可查看修改前后的代码。顶部的加号可在同一窗口打开更多仓库。重启后会恢复已打开的仓库列表。

- 打开仓库、切换标签、恢复窗口或回到前台时，自动刷新当前仓库的目录、提交历史、工作区和推送状态。
- 顶部项目标签的橙点表示有未提交改动（含已暂存、未暂存和未忽略的未跟踪文件），绿色上箭头表示当前分支领先本地上游记录。灰色问号表示无法判断，悬停可查看原因。启动、回到前台或手动刷新时会检查全部标签，切换项目和推送结束时更新对应标签。
- 「推送」旁的数字表示当前分支领先本地上游记录的提交数。自动刷新不联网，远端变化在执行 Git 同步后反映。点击按钮会直接推送到已配置的上游分支，不会强制推送。推送沿用系统 Git 认证配置。
- 在项目目录中选择有未提交变更的文件，可直接用「双栏」或「行内」对比 HEAD 与工作区。未修改的文件直接显示全文。
- 「全文」始终读取当前路径在磁盘上的最新内容，包括从历史提交切换时。切回「双栏」或「行内」即可继续查看原来的差异。
- 支持语法高亮、折叠未修改区域、跳转到上一处或下一处变更。
- 在窗口右上角的「全局设置」调整代码字体、字号和自动换行，设置对所有仓库生效。HTTP/HTTPS 推送默认跟随系统代理，已有 Git 代理配置优先。也可指定 HTTP、HTTPS、SOCKS5 或 SOCKS5H 地址，例如 `http://127.0.0.1:7890`。手动配置仅覆盖 GitDiff 本次及后续推送，不改写 Git 配置。SSH 仍使用原有 SSH 设置。使用 PAC 脚本的网络请手动指定代理。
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

## 发布和更新

应用会从公开的 GitHub Releases 检查更新。GitHub Actions 在推送版本标签后自动构建 macOS Apple Silicon 和 Windows x64 包，并发布 `checksums.txt`。

发布新版本时，提交代码后直接推送带 `v` 前缀的标签。工作流会把标签版本写入应用和安装包元数据。

```sh
git tag v0.1.0
git push origin v0.1.0
```

安装后的应用可以在“全局设置 → 软件更新”中检查、下载并重启安装。GitHub Actions 完成发布后，更新检查才会看到对应版本。
