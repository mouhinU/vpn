#!/bin/bash

# Company VPN GUI 启动脚本

echo "========================================"
echo "   Company VPN - Web图形界面启动器"
echo "========================================"
echo ""

# 检查可执行文件是否存在
if [ ! -f "./company-vpn" ]; then
    echo "❌ 错误: 找不到 company-vpn 可执行文件"
    echo ""
    echo "请先运行以下命令编译程序:"
    echo "  go build -o company-vpn"
    exit 1
fi

# 启动GUI
echo "🚀 正在启动Web图形界面..."
echo ""
./company-vpn gui
