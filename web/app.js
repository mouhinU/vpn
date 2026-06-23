// 全局变量
let servers = [];
let defaultServer = '';
let currentStatus = null;

// 页面加载时初始化
document.addEventListener('DOMContentLoaded', function() {
    loadServers();
    refreshStatus();
    
    // 每30秒自动刷新状态
    setInterval(refreshStatus, 30000);
});

// 加载服务器列表
async function loadServers() {
    try {
        const response = await fetch('/api/servers');
        const data = await response.json();
        
        servers = data.servers || [];
        defaultServer = data.default_server || '';
        
        renderServerList();
    } catch (error) {
        showMessage('加载服务器列表失败: ' + error.message, 'error');
    }
}

// 渲染服务器列表
function renderServerList() {
    const serverListEl = document.getElementById('serverList');
    
    if (servers.length === 0) {
        serverListEl.innerHTML = '<p style="text-align: center; color: #999;">暂无服务器配置</p>';
        return;
    }
    
    serverListEl.innerHTML = servers.map(server => {
        const isDefault = server.name === defaultServer;
        return `
            <div class="server-card ${isDefault ? 'default' : ''}" onclick="selectServer('${server.name}')">
                <div class="server-header">
                    <div class="server-name">${server.name}</div>
                    ${isDefault ? '<div class="server-badge">默认</div>' : ''}
                </div>
                <div class="server-details">
                    <div class="server-detail">
                        <strong>地址:</strong> ${server.address}
                    </div>
                    <div class="server-detail">
                        <strong>类型:</strong> ${getVPNTypeName(server.type)}
                    </div>
                    ${server.username ? `<div class="server-detail"><strong>用户名:</strong> ${server.username}</div>` : ''}
                </div>
                <div class="server-actions">
                    <button class="btn-small btn-primary" onclick="event.stopPropagation(); connectToServer('${server.name}')">
                        连接
                    </button>
                    ${!isDefault ? `<button class="btn-small btn-secondary" onclick="event.stopPropagation(); setDefaultServer('${server.name}')">设为默认</button>` : ''}
                    <button class="btn-small btn-danger" onclick="event.stopPropagation(); removeServer('${server.name}')">
                        删除
                    </button>
                </div>
            </div>
        `;
    }).join('');
}

// VPN类型名称映射
function getVPNTypeName(type) {
    const types = {
        'l2tp': 'L2TP/IPSec',
        'openvpn': 'OpenVPN',
        'wireguard': 'WireGuard'
    };
    return types[type] || type;
}

// 选择服务器（高亮显示）
function selectServer(name) {
    console.log('选中服务器:', name);
}

// 连接到指定服务器
async function connectToServer(name) {
    showLoading('connectBtn');
    
    try {
        const response = await fetch('/api/connect', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ server_name: name })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            showMessage(data.message, 'success');
            setTimeout(refreshStatus, 1000);
        } else {
            showMessage('连接失败: ' + (data.error || '未知错误'), 'error');
        }
    } catch (error) {
        showMessage('连接失败: ' + error.message, 'error');
    } finally {
        hideLoading('connectBtn');
    }
}

// 连接VPN（使用默认服务器）
async function connectVPN() {
    await connectToServer('');
}

// 断开VPN连接
async function disconnectVPN() {
    showLoading('disconnectBtn');
    
    try {
        const response = await fetch('/api/disconnect', {
            method: 'POST'
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            showMessage(data.message, 'success');
            setTimeout(refreshStatus, 1000);
        } else {
            showMessage('断开连接失败: ' + (data.error || '未知错误'), 'error');
        }
    } catch (error) {
        showMessage('断开连接失败: ' + error.message, 'error');
    } finally {
        hideLoading('disconnectBtn');
    }
}

// 刷新连接状态
async function refreshStatus() {
    try {
        const response = await fetch('/api/status');
        const status = await response.json();
        
        currentStatus = status;
        updateStatusDisplay(status);
    } catch (error) {
        console.error('获取状态失败:', error);
    }
}

// 更新状态显示
function updateStatusDisplay(status) {
    const statusCard = document.getElementById('statusCard');
    const statusIndicator = document.getElementById('statusIndicator');
    const statusTitle = document.getElementById('statusTitle');
    const statusInfo = document.getElementById('statusInfo');
    
    if (status.connected) {
        statusCard.className = 'status-card connected';
        statusIndicator.className = 'status-indicator connected';
        statusTitle.textContent = '✓ VPN已连接';
        
        document.getElementById('statusServer').textContent = status.server_name || '-';
        document.getElementById('statusAddress').textContent = status.server_address || '-';
        document.getElementById('statusLocalIP').textContent = status.local_ip || '-';
        document.getElementById('statusDuration').textContent = status.duration || '-';
        
        statusInfo.style.display = 'grid';
    } else {
        statusCard.className = 'status-card disconnected';
        statusIndicator.className = 'status-indicator disconnected';
        statusTitle.textContent = '✗ VPN未连接';
        statusInfo.style.display = 'none';
    }
}

// 添加服务器
async function addServer(event) {
    event.preventDefault();
    
    const name = document.getElementById('serverName').value;
    const address = document.getElementById('serverAddress').value;
    const type = document.getElementById('serverType').value;
    
    if (!name || !address || !type) {
        showMessage('请填写所有必填字段', 'error');
        return;
    }
    
    try {
        const response = await fetch('/api/add', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ name, address, type })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            showMessage(data.message, 'success');
            
            // 清空表单
            document.getElementById('addServerForm').reset();
            
            // 重新加载服务器列表
            await loadServers();
        } else {
            showMessage('添加失败: ' + (data.error || '未知错误'), 'error');
        }
    } catch (error) {
        showMessage('添加失败: ' + error.message, 'error');
    }
}

// 删除服务器
async function removeServer(name) {
    if (!confirm(`确定要删除服务器 "${name}" 吗？`)) {
        return;
    }
    
    try {
        const response = await fetch('/api/remove', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ name })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            showMessage(data.message, 'success');
            await loadServers();
        } else {
            showMessage('删除失败: ' + (data.error || '未知错误'), 'error');
        }
    } catch (error) {
        showMessage('删除失败: ' + error.message, 'error');
    }
}

// 设置默认服务器
async function setDefaultServer(name) {
    try {
        const response = await fetch('/api/set-default', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ name })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            showMessage(data.message, 'success');
            await loadServers();
        } else {
            showMessage('设置失败: ' + (data.error || '未知错误'), 'error');
        }
    } catch (error) {
        showMessage('设置失败: ' + error.message, 'error');
    }
}

// 显示消息
function showMessage(message, type) {
    const messageEl = document.getElementById('message');
    messageEl.innerHTML = `<div class="message ${type}">${message}</div>`;
    
    // 5秒后自动消失
    setTimeout(() => {
        messageEl.innerHTML = '';
    }, 5000);
}

// 显示加载状态
function showLoading(buttonId) {
    const btn = document.getElementById(buttonId);
    const originalText = btn.textContent;
    btn.disabled = true;
    btn.innerHTML = '<span class="loading"></span> 处理中...';
    btn.dataset.originalText = originalText;
}

// 隐藏加载状态
function hideLoading(buttonId) {
    const btn = document.getElementById(buttonId);
    btn.disabled = false;
    btn.textContent = btn.dataset.originalText || btn.textContent;
}
