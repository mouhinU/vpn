# Company VPN - 公司内部VPN连接工具

一个基于Go语言开发的命令行VPN连接管理工具，支持多种VPN协议和跨平台使用。

**🎉 新增Web图形界面（GUI）支持！**

- 📖 [快速开始指南](QUICKSTART.md) - 5分钟快速上手
- 📚 [GUI详细使用说明](GUIDE.md) - 完整功能介绍

## 功能特性

- ✅ 支持多种VPN类型：L2TP/IPSec、OpenVPN、WireGuard
- ✅ 跨平台支持：macOS、Linux、Windows
- ✅ 多服务器配置管理
- ✅ 默认服务器设置
- ✅ 实时连接状态查询
- ✅ 友好的命令行界面
- ✅ JSON格式配置文件
- ✨ **新增** Web图形界面（GUI）支持

## 安装

### 1. 克隆或下载项目

```bash
cd /path/to/company-vpn
```

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 编译

```bash
go build -o company-vpn
```

### 4. 移动到系统路径（可选）

```bash
sudo mv company-vpn /usr/local/bin/
```

## 快速开始

### 1. 初始化配置

```bash
company-vpn init
```

这将创建一个默认的 `servers.json` 配置文件。

### 2. 添加VPN服务器

```bash
# 添加L2TP服务器
company-vpn add office vpn.company.com l2tp

# 添加OpenVPN服务器
company-vpn add home ./home.conf openvpn

# 添加WireGuard服务器
company-vpn add work wg.company.com wireguard
```

### 3. 设置默认服务器

```bash
company-vpn set-default office
```

### 4. 连接到VPN

```bash
# 连接默认服务器
company-vpn connect

# 连接指定服务器
company-vpn connect office
```

### 5. 查看连接状态

```bash
company-vpn status
```

### 6. 断开连接

```bash
company-vpn disconnect
```

### 7. 列出所有服务器

```bash
company-vpn list
```

### 8. 删除服务器

```bash
company-vpn remove office
```

### 9. 启动Web图形界面（GUI）

**方法1: 使用命令行**
```bash
company-vpn gui
```

**方法2: 使用启动脚本（推荐）**
```bash
./start-gui.sh
```

这将在本地启动一个Web服务器，并在浏览器中打开图形化界面。

**默认访问地址**: http://localhost:8080

**GUI功能**:
- 🖥️ 直观的可视化界面
- 🔗 一键连接/断开VPN
- 📊 实时连接状态监控
- ➕ 添加/删除服务器
- ⚙️ 设置默认服务器

详细GUI使用说明请查看 [GUIDE.md](GUIDE.md)

## 配置文件示例

`servers.json`:

```json
{
  "default_server": "office",
  "servers": [
    {
      "name": "office",
      "address": "vpn.company.com",
      "type": "l2tp",
      "username": "your_username",
      "password": "your_password",
      "shared_secret": "your_shared_secret"
    },
    {
      "name": "home",
      "address": "/Users/username/configs/home.ovpn",
      "type": "openvpn"
    },
    {
      "name": "work",
      "address": "work",
      "type": "wireguard"
    }
  ]
}
```

## 命令说明

### connect - 连接到VPN服务器

```bash
company-vpn connect [server-name]
```

如果不指定服务器名称，将使用默认服务器。

### disconnect - 断开VPN连接

```bash
company-vpn disconnect
```

### status - 查看连接状态

```bash
company-vpn status
```

显示当前连接状态、服务器信息和本地IP。

### list - 列出所有服务器

```bash
company-vpn list
```

显示所有已配置的服务器列表。

### add - 添加VPN服务器

```bash
company-vpn add [name] [address] [type]
```

参数：
- `name`: 服务器名称（例如：office, home）
- `address`: 服务器地址或配置文件路径
- `type`: VPN类型（l2tp, openvpn, wireguard）

### remove - 删除VPN服务器

```bash
company-vpn remove [name]
```

### set-default - 设置默认服务器

```bash
company-vpn set-default [name]
```

### init - 初始化配置文件

```bash
company-vpn init [-c config_file]
```

## 支持的VPN类型

### L2TP/IPSec
- macOS: 使用系统网络设置
- Linux: 需要安装 xl2tpd
- Windows: 使用系统内置L2TP客户端

### OpenVPN
- 需要安装 OpenVPN 客户端
- macOS: `brew install openvpn`
- Linux: `sudo apt-get install openvpn`
- Windows: 从 openvpn.net 下载安装

### WireGuard
- 需要安装 WireGuard
- macOS: `brew install wireguard-tools`
- Linux: `sudo apt-get install wireguard`
- Windows: 从 wireguard.com 下载安装

## 开发

### 项目结构

```
company-vpn/
├── main.go              # 主程序入口
├── cmd/
│   └── root.go          # 命令行命令定义
├── config/
│   └── config.go        # 配置管理
├── vpn/
│   └── manager.go       # VPN连接管理
├── web/
│   ├── server.go        # Web服务器和API
│   ├── index.html       # Web界面HTML
│   └── app.js           # Web界面JavaScript
├── go.mod               # Go模块文件
└── servers.json         # 服务器配置文件
```

### 添加新的VPN类型

1. 在 `vpn/manager.go` 中添加新的连接方法
2. 在 `connect*()` 函数中添加case分支
3. 实现对应平台的连接逻辑

### 构建不同平台的版本

```bash
# macOS
GOOS=darwin GOARCH=amd64 go build -o company-vpn-macos

# Linux
GOOS=linux GOARCH=amd64 go build -o company-vpn-linux

# Windows
GOOS=windows GOARCH=amd64 go build -o company-vpn.exe
```

## 注意事项

1. **权限要求**: 某些VPN连接可能需要root/administrator权限
2. **依赖软件**: 确保已安装相应的VPN客户端软件
3. **防火墙设置**: 确保防火墙允许VPN连接
4. **网络环境**: 某些网络环境可能限制VPN连接

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 联系方式

如有问题或建议，请提交Issue。
