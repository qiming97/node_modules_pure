# Node Modules Pure

<p align="center">
  <img src="build/appicon.png" width="128" height="128" alt="Node Modules Pure">
</p>

<p align="center">
  <strong>🧹 A beautiful desktop app to clean up unused node_modules and free up disk space</strong>
</p>

<p align="center">
  <a href="#english">English</a> •
  <a href="#中文">中文</a>
</p>

---

## English

### ✨ Features

- 🔍 **Recursive Scanning** - Scan multiple directories and all subdirectories for node_modules
- 📊 **Real-time Progress** - Watch scanning progress with live updates
- 📅 **Time-based Filtering** - Filter projects by last modified date (e.g., older than 30 days)
- 💾 **Size Analysis** - See how much disk space each node_modules folder occupies
- ✅ **Batch Selection** - Select all, select by age, or pick individual projects
- 🗑️ **Safe Deletion** - Delete selected node_modules with confirmation
- 💿 **Path Persistence** - Automatically saves your scan paths for next session
- 🎨 **Modern UI** - Beautiful dark theme with intuitive interface

### 📸 Screenshots

<!-- Add your screenshots here -->
<!-- ![Screenshot](screenshots/main.png) -->

### 🚀 Installation

#### Download Pre-built Binaries

Download the latest release for your platform from the [Releases](https://github.com/qiming97/node_modules_pure/releases) page.

#### Build from Source

Prerequisites:
- [Go](https://go.dev/) 1.18+
- [Node.js](https://nodejs.org/) 16+
- [Wails](https://wails.io/) v2

```bash
# Clone the repository
git clone https://github.com/qiming97/node_modules_pure.git
cd node_modules_pure

# Install Wails CLI (if not installed)
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Build the application
wails build

# Or run in development mode
wails dev
```

### 📖 Usage

1. **Add Paths** - Click the `+` button to add directories you want to scan
2. **Scan** - Click "Start Scan" to find all node_modules folders
3. **Filter** - Use the filter to show projects older than N days
4. **Select** - Check the projects you want to clean up
5. **Delete** - Click "Delete" to remove selected node_modules

### ⚙️ Configuration

Configuration is stored at `~/.node_clean/config.json`:

```json
{
  "scanPaths": [
    "/path/to/your/projects",
    "/another/path"
  ]
}
```

### 🛠️ Tech Stack

- **Backend**: [Go](https://go.dev/) + [Wails](https://wails.io/)
- **Frontend**: [Vue 3](https://vuejs.org/) + [TypeScript](https://www.typescriptlang.org/)

### 📄 License

MIT License - see [LICENSE](LICENSE) for details.

---

## 中文

### ✨ 功能特点

- 🔍 **递归扫描** - 扫描多个目录及其所有子目录中的 node_modules
- 📊 **实时进度** - 实时显示扫描进度和已发现的项目
- 📅 **按时间筛选** - 按最后修改时间筛选项目（如超过30天未使用）
- 💾 **空间分析** - 查看每个 node_modules 文件夹占用的磁盘空间
- ✅ **批量选择** - 全选、按天数选择或逐个勾选
- 🗑️ **安全删除** - 删除前确认，避免误操作
- 💿 **路径记忆** - 自动保存扫描路径，下次打开自动恢复
- 🎨 **现代界面** - 精美的深色主题，直观易用

### 📸 截图

<!-- 在此添加截图 -->
<!-- ![截图](screenshots/main.png) -->

### 🚀 安装

#### 下载预编译版本

从 [Releases](https://github.com/qiming97/node_modules_pure/releases) 页面下载适合你系统的版本。

#### 从源码构建

环境要求:
- [Go](https://go.dev/) 1.18+
- [Node.js](https://nodejs.org/) 16+
- [Wails](https://wails.io/) v2

```bash
# 克隆仓库
git clone https://github.com/qiming97/node_modules_pure.git
cd node_modules_pure

# 安装 Wails CLI（如未安装）
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 构建应用
wails build

# 或以开发模式运行
wails dev
```

### 📖 使用方法

1. **添加路径** - 点击 `+` 按钮添加要扫描的目录
2. **扫描** - 点击"开始扫描"查找所有 node_modules 文件夹
3. **筛选** - 使用筛选器显示超过 N 天的项目
4. **选择** - 勾选要清理的项目
5. **删除** - 点击"删除"移除选中的 node_modules

### ⚙️ 配置

配置文件保存在 `~/.node_clean/config.json`:

```json
{
  "scanPaths": [
    "/你的/项目/路径",
    "/另一个/路径"
  ]
}
```

### 🛠️ 技术栈

- **后端**: [Go](https://go.dev/) + [Wails](https://wails.io/)
- **前端**: [Vue 3](https://vuejs.org/) + [TypeScript](https://www.typescriptlang.org/)

### 📄 开源协议

MIT License - 详见 [LICENSE](LICENSE) 文件。

---

## 🤝 Contributing | 贡献

Contributions are welcome! Feel free to submit issues and pull requests.

欢迎贡献代码！请随时提交 Issue 和 Pull Request。

## 📬 Contact | 联系

- **Telegram**: [@john523100](https://t.me/john523100)
- **GitHub**: [@qiming97](https://github.com/qiming97)

## ⭐ Star History

If you find this project helpful, please give it a star! ⭐

如果这个项目对你有帮助，请点个 Star！⭐

---

## ❤️ Support | 支持作者

If you find this project useful, consider supporting the developer:

如果这个项目对你有帮助，可以请作者喝杯咖啡：

### WeChat Pay | 微信支付

<img src="frontend/src/assets/images/wechat-pay.jpg" width="200" alt="WeChat Pay">

### USDT (TRC20)

```
TEKdbHeQez6ry5MbjHz7S6tAFTuLCJTVGp
```

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/qiming97">qiming97</a>
</p>
