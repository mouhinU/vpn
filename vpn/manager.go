package vpn

import (
	"company-vpn/config"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// ConnectionStatus 表示VPN连接状态
type ConnectionStatus struct {
	Connected     bool
	ServerName    string
	ServerAddress string
	LocalIP       string
	Duration      string
}

// Manager VPN连接管理器
type Manager struct {
	server *config.Server
}

// NewManager 创建新的VPN管理器实例
func NewManager(server *config.Server) *Manager {
	return &Manager{
		server: server,
	}
}

// Connect 连接到VPN服务器
func (m *Manager) Connect() error {
	if m.server == nil {
		return fmt.Errorf("未指定服务器配置")
	}

	switch runtime.GOOS {
	case "darwin":
		return m.connectMac()
	case "linux":
		return m.connectLinux()
	case "windows":
		return m.connectWindows()
	default:
		return fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}
}

// Disconnect 断开VPN连接
func (m *Manager) Disconnect() error {
	switch runtime.GOOS {
	case "darwin":
		return m.disconnectMac()
	case "linux":
		return m.disconnectLinux()
	case "windows":
		return m.disconnectWindows()
	default:
		return fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}
}

// GetStatus 获取当前连接状态
func (m *Manager) GetStatus() (*ConnectionStatus, error) {
	switch runtime.GOOS {
	case "darwin":
		return m.getStatusMac()
	case "linux":
		return m.getStatusLinux()
	case "windows":
		return m.getStatusWindows()
	default:
		return nil, fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}
}

// macOS 连接实现
func (m *Manager) connectMac() error {
	switch m.server.Type {
	case "l2tp":
		return m.connectL2TPMac()
	case "openvpn":
		return m.connectOpenVPNMmac()
	case "wireguard":
		return m.connectWireGuardMac()
	default:
		return fmt.Errorf("不支持的VPN类型: %s", m.server.Type)
	}
}

// macOS L2TP连接
func (m *Manager) connectL2TPMac() error {
	// 使用AppleScript或networksetup命令连接L2TP
	cmd := exec.Command("scutil", "--nc", "start", m.server.Name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动VPN连接失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// macOS OpenVPN连接
func (m *Manager) connectOpenVPNMmac() error {
	// 需要安装OpenVPN客户端
	cmd := exec.Command("openvpn", "--config", m.server.Address)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动OpenVPN失败: %w", err)
	}
	return nil
}

// macOS WireGuard连接
func (m *Manager) connectWireGuardMac() error {
	cmd := exec.Command("wg-quick", "up", m.server.Name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动WireGuard失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// Linux 连接实现
func (m *Manager) connectLinux() error {
	switch m.server.Type {
	case "l2tp":
		return m.connectL2TPLinux()
	case "openvpn":
		return m.connectOpenVPNLinux()
	case "wireguard":
		return m.connectWireGuardLinux()
	default:
		return fmt.Errorf("不支持的VPN类型: %s", m.server.Type)
	}
}

// Linux L2TP连接
func (m *Manager) connectL2TPLinux() error {
	cmd := exec.Command("xl2tpd-control", "tunnel", m.server.Name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("启动L2TP连接失败: %w", err)
	}
	return nil
}

// Linux OpenVPN连接
func (m *Manager) connectOpenVPNLinux() error {
	cmd := exec.Command("sudo", "openvpn", "--config", m.server.Address, "--daemon")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("启动OpenVPN失败: %w", err)
	}
	return nil
}

// Linux WireGuard连接
func (m *Manager) connectWireGuardLinux() error {
	cmd := exec.Command("sudo", "wg-quick", "up", m.server.Name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动WireGuard失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// Windows 连接实现
func (m *Manager) connectWindows() error {
	switch m.server.Type {
	case "l2tp":
		return m.connectL2TPWindows()
	case "openvpn":
		return m.connectOpenVPNWindows()
	case "wireguard":
		return m.connectWireGuardWindows()
	default:
		return fmt.Errorf("不支持的VPN类型: %s", m.server.Type)
	}
}

// Windows L2TP连接
func (m *Manager) connectL2TPWindows() error {
	cmd := exec.Command("rasdial", m.server.Name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动L2TP连接失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// Windows OpenVPN连接
func (m *Manager) connectOpenVPNWindows() error {
	cmd := exec.Command("openvpn-gui", "--connect", m.server.Address)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动OpenVPN失败: %w", err)
	}
	return nil
}

// Windows WireGuard连接
func (m *Manager) connectWireGuardWindows() error {
	cmd := exec.Command("wg", "setconf", m.server.Name, m.server.Address)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动WireGuard失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// macOS 断开连接
func (m *Manager) disconnectMac() error {
	cmd := exec.Command("scutil", "--nc", "stop", m.server.Name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("断开VPN连接失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// Linux 断开连接
func (m *Manager) disconnectLinux() error {
	switch m.server.Type {
	case "l2tp":
		cmd := exec.Command("xl2tpd-control", "terminate")
		return cmd.Run()
	case "openvpn":
		cmd := exec.Command("sudo", "pkill", "openvpn")
		return cmd.Run()
	case "wireguard":
		cmd := exec.Command("sudo", "wg-quick", "down", m.server.Name)
		return cmd.Run()
	}
	return fmt.Errorf("不支持的VPN类型: %s", m.server.Type)
}

// Windows 断开连接
func (m *Manager) disconnectWindows() error {
	cmd := exec.Command("rasdial", m.server.Name, "/DISCONNECT")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("断开VPN连接失败: %w, 输出: %s", err, string(output))
	}
	return nil
}

// macOS 获取状态
func (m *Manager) getStatusMac() (*ConnectionStatus, error) {
	cmd := exec.Command("scutil", "--nc", "status")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("获取VPN状态失败: %w", err)
	}

	status := &ConnectionStatus{
		Connected: strings.Contains(string(output), "Connected"),
	}

	if status.Connected {
		// 尝试获取本地IP
		ifaces, _ := net.Interfaces()
		for _, iface := range ifaces {
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						status.LocalIP = ipnet.IP.String()
					}
				}
			}
		}
		status.Duration = "未知"
	}

	return status, nil
}

// Linux 获取状态
func (m *Manager) getStatusLinux() (*ConnectionStatus, error) {
	// 检查是否有VPN相关的网络接口
	cmd := exec.Command("ip", "link", "show")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口失败: %w", err)
	}

	status := &ConnectionStatus{
		Connected: strings.Contains(string(output), "tun") || 
		          strings.Contains(string(output), "ppp") ||
		          strings.Contains(string(output), "wg"),
	}

	if status.Connected {
		// 获取隧道接口IP
		cmd := exec.Command("ip", "addr", "show", "dev", "tun0")
		if output, err := cmd.CombinedOutput(); err == nil {
			status.LocalIP = extractIP(string(output))
		}
		status.Duration = "未知"
	}

	return status, nil
}

// Windows 获取状态
func (m *Manager) getStatusWindows() (*ConnectionStatus, error) {
	cmd := exec.Command("rasdial")
	output, err := cmd.CombinedOutput()
	
	status := &ConnectionStatus{
		Connected: err == nil && strings.Contains(string(output), "connected"),
	}

	if status.Connected {
		// 获取网络信息
		cmd := exec.Command("ipconfig")
		if output, err := cmd.CombinedOutput(); err == nil {
			status.LocalIP = extractWindowsIP(string(output))
		}
		status.Duration = "未知"
	}

	return status, nil
}

// 辅助函数：从ipconfig输出中提取IP
func extractIP(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "inet ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return parts[1]
			}
		}
	}
	return ""
}

// 辅助函数：从Windows ipconfig提取IP
func extractWindowsIP(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "IPv4") {
			parts := strings.Split(line, ":")
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

// IsConnected 检查是否已连接（简化版本）
func IsConnected() bool {
	// 简单的连通性检查
	timeout := time.Second * 2
	conn, err := net.DialTimeout("tcp", "8.8.8.8:53", timeout)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
