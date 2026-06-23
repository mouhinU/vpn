package cmd

import (
	"company-vpn/config"
	"company-vpn/vpn"
	"company-vpn/web"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var cfgFile string

// rootCmd 根命令
var rootCmd = &cobra.Command{
	Use:   "company-vpn",
	Short: "公司内部VPN连接工具",
	Long: `一个用于管理公司内部VPN连接的工具
支持多服务器配置、连接状态监控等功能

支持的VPN类型:
  - L2TP/IPSec
  - OpenVPN
  - WireGuard`,
}

// Execute 执行根命令
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "./servers.json", "配置文件路径")

	// 添加子命令
	rootCmd.AddCommand(cmdConnect)
	rootCmd.AddCommand(cmdDisconnect)
	rootCmd.AddCommand(cmdStatus)
	rootCmd.AddCommand(cmdList)
	rootCmd.AddCommand(cmdAdd)
	rootCmd.AddCommand(cmdRemove)
	rootCmd.AddCommand(cmdInit)
	rootCmd.AddCommand(cmdSetDefault)
	rootCmd.AddCommand(cmdGUI)
}

// connectCmd 连接命令
var cmdConnect = &cobra.Command{
	Use:   "connect [server-name]",
	Short: "连接到VPN服务器",
	Long:  "连接到指定的VPN服务器，如果不指定服务器名称则使用默认服务器",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}

		var serverName string
		if len(args) > 0 {
			serverName = args[0]
		} else if cfg.DefaultServer != "" {
			serverName = cfg.DefaultServer
		} else {
			return fmt.Errorf("请指定服务器名称或设置默认服务器 (使用 'company-vpn set-default <name>')")
		}

		server := cfg.GetServer(serverName)
		if server == nil {
			return fmt.Errorf("未找到服务器: %s", serverName)
		}

		fmt.Printf("正在连接到 %s (%s)...\n", server.Name, server.Address)
		
		manager := vpn.NewManager(server)
		if err := manager.Connect(); err != nil {
			return fmt.Errorf("连接失败: %w", err)
		}

		fmt.Println("✓ 连接成功!")
		return nil
	},
}

// disconnectCmd 断开连接命令
var cmdDisconnect = &cobra.Command{
	Use:   "disconnect",
	Short: "断开VPN连接",
	RunE: func(cmd *cobra.Command, args []string) error {
		manager := vpn.NewManager(nil)
		if err := manager.Disconnect(); err != nil {
			return fmt.Errorf("断开连接失败: %w", err)
		}
		fmt.Println("✓ 已断开连接")
		return nil
	},
}

// statusCmd 状态命令
var cmdStatus = &cobra.Command{
	Use:   "status",
	Short: "查看连接状态",
	RunE: func(cmd *cobra.Command, args []string) error {
		manager := vpn.NewManager(nil)
		status, err := manager.GetStatus()
		if err != nil {
			return fmt.Errorf("获取状态失败: %w", err)
		}

		if status.Connected {
			fmt.Println("✓ VPN已连接")
			fmt.Printf("  服务器: %s\n", status.ServerName)
			fmt.Printf("  地址: %s\n", status.ServerAddress)
			fmt.Printf("  本地IP: %s\n", status.LocalIP)
			fmt.Printf("  连接时长: %s\n", status.Duration)
		} else {
			fmt.Println("✗ VPN未连接")
		}
		return nil
	},
}

// listCmd 列出服务器命令
var cmdList = &cobra.Command{
	Use:   "list",
	Short: "列出所有服务器",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}

		if len(cfg.Servers) == 0 {
			fmt.Println("没有配置的服务器")
			return nil
		}

		fmt.Printf("已配置的服务器 (共%d个):\n\n", len(cfg.Servers))
		for i, server := range cfg.Servers {
			defaultMark := ""
			if server.Name == cfg.DefaultServer {
				defaultMark = " (默认)"
			}
			fmt.Printf("%d. %s%s\n", i+1, server.Name, defaultMark)
			fmt.Printf("   地址: %s\n", server.Address)
			fmt.Printf("   类型: %s\n", server.Type)
			if server.Username != "" {
				fmt.Printf("   用户名: %s\n", server.Username)
			}
			fmt.Println()
		}
		return nil
	},
}

// addCmd 添加服务器命令
var cmdAdd = &cobra.Command{
	Use:   "add [name] [address] [type]",
	Short: "添加VPN服务器",
	Long: `添加VPN服务器配置

参数:
  name    - 服务器名称 (例如: office, home)
  address - 服务器地址 (例如: vpn.company.com 或 /path/to/config.ovpn)
  type    - VPN类型 (l2tp, openvpn, wireguard)

示例:
  company-vpn add office vpn.company.com l2tp
  company-vpn add home ./home.conf openvpn
  company-vpn add work wg.company.com wireguard`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			cfg = &config.Config{
				Servers: make([]config.Server, 0),
			}
		}

		name := args[0]
		address := args[1]
		vpnType := args[2]

		// 验证VPN类型
		validTypes := map[string]bool{
			"l2tp":      true,
			"openvpn":   true,
			"wireguard": true,
		}
		if !validTypes[vpnType] {
			return fmt.Errorf("不支持的VPN类型: %s (支持: l2tp, openvpn, wireguard)", vpnType)
		}

		// 检查是否已存在
		if cfg.GetServer(name) != nil {
			return fmt.Errorf("服务器已存在: %s", name)
		}

		newServer := config.Server{
			Name:    name,
			Address: address,
			Type:    vpnType,
		}

		cfg.Servers = append(cfg.Servers, newServer)
		
		if err := cfg.SaveConfig(cfgFile); err != nil {
			return fmt.Errorf("保存配置失败: %w", err)
		}

		fmt.Printf("✓ 成功添加服务器: %s\n", name)
		return nil
	},
}

// removeCmd 删除服务器命令
var cmdRemove = &cobra.Command{
	Use:   "remove [name]",
	Short: "删除VPN服务器",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}

		name := args[0]
		if err := cfg.RemoveServer(name); err != nil {
			return err
		}

		if err := cfg.SaveConfig(cfgFile); err != nil {
			return fmt.Errorf("保存配置失败: %w", err)
		}

		fmt.Printf("✓ 成功删除服务器: %s\n", name)
		return nil
	},
}

// initCmd 初始化配置命令
var cmdInit = &cobra.Command{
	Use:   "init",
	Short: "初始化配置文件",
	Long:  "创建默认的配置文件，包含示例服务器配置",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 检查文件是否已存在
		if _, err := os.Stat(cfgFile); err == nil {
			fmt.Printf("配置文件已存在: %s\n", cfgFile)
			fmt.Print("是否覆盖? (y/n): ")
			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" {
				fmt.Println("取消操作")
				return nil
			}
		}

		cfg := &config.Config{
			DefaultServer: "office",
			Servers: []config.Server{
				{
					Name:    "office",
					Address: "vpn.company.com",
					Type:    "l2tp",
				},
			},
		}

		if err := cfg.SaveConfig(cfgFile); err != nil {
			return fmt.Errorf("保存配置失败: %w", err)
		}

		fmt.Printf("✓ 配置文件已创建: %s\n", cfgFile)
		fmt.Println("\n您可以:")
		fmt.Println("  1. 编辑配置文件添加更多服务器")
		fmt.Println("  2. 使用 'company-vpn add' 命令添加服务器")
		fmt.Println("  3. 使用 'company-vpn connect' 连接到VPN")
		return nil
	},
}

// setDefaultCmd 设置默认服务器命令
var cmdSetDefault = &cobra.Command{
	Use:   "set-default [name]",
	Short: "设置默认VPN服务器",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("加载配置失败: %w", err)
		}

		name := args[0]
		if cfg.GetServer(name) == nil {
			return fmt.Errorf("服务器不存在: %s", name)
		}

		cfg.DefaultServer = name
		if err := cfg.SaveConfig(cfgFile); err != nil {
			return fmt.Errorf("保存配置失败: %w", err)
		}

		fmt.Printf("✓ 默认服务器已设置为: %s\n", name)
		return nil
	},
}

// guiCmd 启动Web GUI界面
var cmdGUI = &cobra.Command{
	Use:   "gui",
	Short: "启动Web图形界面",
	Long:  "启动Web图形用户界面，通过浏览器管理VPN连接",
	RunE: func(cmd *cobra.Command, args []string) error {
		port := 8080 // 默认端口
		
		// 检查配置文件是否存在
		if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
			fmt.Println("配置文件不存在，正在创建默认配置...")
			cfg := &config.Config{
				DefaultServer: "office",
				Servers: []config.Server{
					{
						Name:    "office",
						Address: "vpn.company.com",
						Type:    "l2tp",
					},
				},
			}
			if err := cfg.SaveConfig(cfgFile); err != nil {
				return fmt.Errorf("保存配置失败: %w", err)
			}
			fmt.Printf("✓ 配置文件已创建: %s\n", cfgFile)
		}
		
		fmt.Printf("正在启动Web界面...\n")
		fmt.Printf("配置文件: %s\n", cfgFile)
		fmt.Printf("\n请在浏览器中访问: http://localhost:%d\n", port)
		fmt.Println("按 Ctrl+C 停止服务")
		
		// 启动Web服务器
		server := web.NewServer(cfgFile, port)
		return server.Start()
	},
}
