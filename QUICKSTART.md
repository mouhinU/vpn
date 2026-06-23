# Company VPN - 快速开始指南

## 🚀 5分钟快速上手

### 1. 编译程序

```bash
cd /Users/mac/Demo/vpn
go build -o company-vpn
```

### 2. 启动Web图形界面

**方式一：使用启动脚本（推荐）**
```bash
./start-gui.sh
```

**方式二：直接运行命令**
```bash
./company-vpn gui
```

### 3. 访问界面

在浏览器中打开：**http://localhost:8080**

### 4. 添加第一个VPN服务器

在Web界面中：
1. 找到"添加新服务器"表单
2. 填写信息：
   - 服务器名称：`office`
   - 服务器地址：`vpn.company.com`
   - VPN类型：选择 `L2TP/IPSec`
3. 点击"添加服务器"按钮

### 5. 连接VPN

在服务器列表中：
1. 找到刚添加的 `office` 服务器
2. 点击"连接"按钮
3. 等待连接成功提示

✅ 完成！你现在已经连接到VPN了。

---

## 📋 常用操作速查

### 命令行操作

```bash
# 查看所有命令
./company-vpn --help

# 列出所有服务器
./company-vpn list

# 连接默认服务器
./company-vpn connect

# 连接指定服务器
./company-vpn connect office

# 断开连接
./company-vpn disconnect

# 查看连接状态
./company-vpn status

# 添加服务器
./company-vpn add office vpn.company.com l2tp

# 删除服务器
./company-vpn remove office

# 设置默认服务器
./company-vpn set-default office
```

### Web GUI操作

- **连接**: 点击服务器卡片上的"连接"按钮
- **断开**: 点击顶部的"断开连接"按钮
- **添加服务器**: 填写底部表单
- **删除服务器**: 点击服务器卡片上的"删除"按钮
- **设默认**: 点击"设为默认"按钮

---

## 🎨 Web GUI功能亮点

✨ **可视化界面**
- 直观的连接状态显示
- 美观的服务器列表卡片
- 实时状态更新

🔧 **完整管理**
- 添加/删除服务器
- 设置默认服务器
- 一键连接/断开

📊 **实时监控**
- 连接状态指示器
- 服务器信息显示
- 本地IP地址显示
- 连接时长统计

---

## ❓ 常见问题

### Q: 如何停止Web服务器？
按 `Ctrl + C` 即可停止。

### Q: 端口8080被占用了怎么办？
目前版本固定使用8080端口，后续版本会支持自定义端口。

### Q: 可以在手机上访问吗？
当前仅支持本地访问（localhost），暂不支持远程访问。

### Q: 配置保存在哪里？
所有配置保存在 `servers.json` 文件中。

### Q: 支持哪些VPN类型？
- L2TP/IPSec
- OpenVPN
- WireGuard

---

## 📖 更多帮助

- 详细GUI使用说明：查看 [GUIDE.md](GUIDE.md)
- 完整文档：查看 [README.md](README.md)

---

## 💡 小贴士

1. **首次使用建议**：先使用Web GUI添加服务器，更直观方便
2. **日常使用**：推荐使用Web GUI，操作简单直观
3. **批量操作**：可以使用命令行快速添加多个服务器
4. **配置文件**：可以手动编辑 `servers.json` 进行高级配置

---

**祝你使用愉快！** 🎉
