package web

import (
	"company-vpn/config"
	"company-vpn/vpn"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// Server Web服务器
type Server struct {
	configPath string
	port       int
}

// NewServer 创建新的Web服务器
func NewServer(configPath string, port int) *Server {
	return &Server{
		configPath: configPath,
		port:       port,
	}
}

// Start 启动Web服务器
func (s *Server) Start() error {
	// 设置路由
	http.HandleFunc("/", s.handleIndex)
	http.HandleFunc("/api/servers", s.handleServers)
	http.HandleFunc("/api/connect", s.handleConnect)
	http.HandleFunc("/api/disconnect", s.handleDisconnect)
	http.HandleFunc("/api/status", s.handleStatus)
	http.HandleFunc("/api/add", s.handleAdd)
	http.HandleFunc("/api/remove", s.handleRemove)
	http.HandleFunc("/api/set-default", s.handleSetDefault)

	addr := fmt.Sprintf(":%d", s.port)
	fmt.Printf("Web界面已启动，访问 http://localhost%s\n", addr)
	return http.ListenAndServe(addr, nil)
}

// handleIndex 处理首页请求
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// 读取index.html文件
	execPath, err := os.Executable()
	if err != nil {
		http.Error(w, "无法获取执行路径", http.StatusInternalServerError)
		return
	}

	execDir := filepath.Dir(execPath)
	indexFile := filepath.Join(execDir, "web", "index.html")

	data, err := os.ReadFile(indexFile)
	if err != nil {
		// 如果找不到文件，返回错误
		http.Error(w, "无法加载页面文件", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

// handleServers 获取所有服务器列表
func (s *Server) handleServers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	cfg, err := config.LoadConfig(s.configPath)
	if err != nil {
		respondError(w, fmt.Errorf("加载配置失败: %w", err))
		return
	}

	respondJSON(w, map[string]interface{}{
		"default_server": cfg.DefaultServer,
		"servers":        cfg.Servers,
	})
}

// handleConnect 连接到VPN
func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ServerName string `json:"server_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, fmt.Errorf("无效的请求数据: %w", err))
		return
	}

	cfg, err := config.LoadConfig(s.configPath)
	if err != nil {
		respondError(w, fmt.Errorf("加载配置失败: %w", err))
		return
	}

	var serverName string
	if req.ServerName != "" {
		serverName = req.ServerName
	} else if cfg.DefaultServer != "" {
		serverName = cfg.DefaultServer
	} else {
		respondError(w, fmt.Errorf("请指定服务器名称或设置默认服务器"))
		return
	}

	server := cfg.GetServer(serverName)
	if server == nil {
		respondError(w, fmt.Errorf("未找到服务器: %s", serverName))
		return
	}

	manager := vpn.NewManager(server)
	if err := manager.Connect(); err != nil {
		respondError(w, fmt.Errorf("连接失败: %w", err))
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("成功连接到 %s", serverName),
	})
}

// handleDisconnect 断开VPN连接
func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	manager := vpn.NewManager(nil)
	if err := manager.Disconnect(); err != nil {
		respondError(w, fmt.Errorf("断开连接失败: %w", err))
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "已断开连接",
	})
}

// handleStatus 获取连接状态
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	manager := vpn.NewManager(nil)
	status, err := manager.GetStatus()
	if err != nil {
		respondError(w, fmt.Errorf("获取状态失败: %w", err))
		return
	}

	respondJSON(w, status)
}

// handleAdd 添加服务器
func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	var server config.Server
	if err := json.NewDecoder(r.Body).Decode(&server); err != nil {
		respondError(w, fmt.Errorf("无效的请求数据: %w", err))
		return
	}

	// 验证VPN类型
	validTypes := map[string]bool{
		"l2tp":      true,
		"openvpn":   true,
		"wireguard": true,
	}
	if !validTypes[server.Type] {
		respondError(w, fmt.Errorf("不支持的VPN类型: %s", server.Type))
		return
	}

	cfg, err := config.LoadConfig(s.configPath)
	if err != nil {
		cfg = &config.Config{
			Servers: make([]config.Server, 0),
		}
	}

	// 检查是否已存在
	if cfg.GetServer(server.Name) != nil {
		respondError(w, fmt.Errorf("服务器已存在: %s", server.Name))
		return
	}

	cfg.Servers = append(cfg.Servers, server)

	if err := cfg.SaveConfig(s.configPath); err != nil {
		respondError(w, fmt.Errorf("保存配置失败: %w", err))
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("成功添加服务器: %s", server.Name),
	})
}

// handleRemove 删除服务器
func (s *Server) handleRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, fmt.Errorf("无效的请求数据: %w", err))
		return
	}

	cfg, err := config.LoadConfig(s.configPath)
	if err != nil {
		respondError(w, fmt.Errorf("加载配置失败: %w", err))
		return
	}

	if err := cfg.RemoveServer(req.Name); err != nil {
		respondError(w, err)
		return
	}

	if err := cfg.SaveConfig(s.configPath); err != nil {
		respondError(w, fmt.Errorf("保存配置失败: %w", err))
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("成功删除服务器: %s", req.Name),
	})
}

// handleSetDefault 设置默认服务器
func (s *Server) handleSetDefault(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, fmt.Errorf("无效的请求数据: %w", err))
		return
	}

	cfg, err := config.LoadConfig(s.configPath)
	if err != nil {
		respondError(w, fmt.Errorf("加载配置失败: %w", err))
		return
	}

	if cfg.GetServer(req.Name) == nil {
		respondError(w, fmt.Errorf("服务器不存在: %s", req.Name))
		return
	}

	cfg.DefaultServer = req.Name
	if err := cfg.SaveConfig(s.configPath); err != nil {
		respondError(w, fmt.Errorf("保存配置失败: %w", err))
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("默认服务器已设置为: %s", req.Name),
	})
}

// respondJSON 返回JSON响应
func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// respondError 返回错误响应
func respondError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{
		"error": err.Error(),
	})
}
