// DOM元素
const usernameDisplay = document.getElementById('username');
const logoutBtn = document.getElementById('logoutBtn');
const historyList = document.getElementById('historyList');
const refreshHistoryBtn = document.getElementById('refreshHistoryBtn');

// 初始化
document.addEventListener('DOMContentLoaded', () => {
    // 检查登录状态
    checkLoginStatus();
    
    // 加载历史记录
    loadHistory();
    
    // 绑定刷新按钮
    refreshHistoryBtn.addEventListener('click', loadHistory);
});

// 检查登录状态
async function checkLoginStatus() {
    // 检查是否有 token
    if (!isLoggedIn()) {
        window.location.href = '/login.html';
        return;
    }
    
    try {
        const response = await authenticatedFetch('/api/user');
        const data = await response.json();
        
        if (data.loggedIn) {
            // 已登录
            usernameDisplay.textContent = `👤 ${data.username}`;
            logoutBtn.style.display = 'inline-block';
            
            // 绑定退出按钮
            logoutBtn.addEventListener('click', handleLogout);
        } else {
            // 未登录，跳转到登录页面
            removeToken();
            window.location.href = '/login.html';
        }
    } catch (error) {
        console.error('检查登录状态失败:', error);
        // 网络错误也跳转到登录页
        removeToken();
        window.location.href = '/login.html';
    }
}

// 处理登出
async function handleLogout() {
    try {
        const response = await authenticatedFetch('/api/logout', {
            method: 'POST',
        });
        
        if (response.ok) {
            // 删除 token
            removeToken();
            // 登出成功，跳转到登录页
            window.location.href = '/login.html';
        } else {
            customAlert('登出失败，请重试', '错误');
        }
    } catch (error) {
        // 即使请求失败，也清除本地 token
        removeToken();
        window.location.href = '/login.html';
    }
}

// 加载历史记录
async function loadHistory() {
    historyList.innerHTML = '<div class="history-loading">加载中...</div>';
    
    try {
        const response = await authenticatedFetch('/api/history?limit=50');
        const data = await response.json();
        
        if (response.ok && data.histories) {
            displayHistory(data.histories);
        } else {
            historyList.innerHTML = '<div class="history-empty">暂无历史记录</div>';
        }
    } catch (error) {
        console.error('加载历史记录失败:', error);
        historyList.innerHTML = '<div class="history-error">❌ 加载失败，请刷新重试</div>';
    }
}

// 显示历史记录
function displayHistory(histories) {
    if (!histories || histories.length === 0) {
        historyList.innerHTML = '<div class="history-empty">📭 暂无历史记录</div>';
        return;
    }
    
    historyList.innerHTML = '';
    
    histories.forEach(h => {
        const item = document.createElement('div');
        item.className = 'history-item';
        
        const desc = h.description || '直接输入的代码';
        
        // 创建图片预览URL - 使用diagramID从数据库获取
        const thumbnailUrl = h.diagramID ? `/api/history/thumbnail?id=${encodeURIComponent(h.diagramID)}` : null;
        
        item.innerHTML = `
            <div class="history-header">
                <span class="history-type">${h.diagramType || '未知'}</span>
                <span class="history-version">v${h.versionNum || 1}</span>
                <span class="history-time">${formatTime(h.createdAt)}</span>
            </div>
            <div class="history-desc" title="${escapeHtml(desc)}">${desc}</div>
            <div class="history-thumbnail">
                <div class="history-thumbnail-loading">加载中...</div>
            </div>
            <div class="history-code-preview">
                <pre>${escapeHtml(h.mermaidCode.substring(0, 100))}${h.mermaidCode.length > 100 ? '...' : ''}</pre>
            </div>
            <div class="history-actions">
                <button class="history-btn restore-btn" data-id="${h.id}" data-desc="${escapeHtml(h.description)}" data-code="${escapeHtml(h.mermaidCode)}">
                    ↩️ 编辑
                </button>
                <button class="history-btn versions-btn" data-history-id="${h.id}">
                    📜 版本
                </button>
                <button class="history-btn delete-btn" data-id="${h.id}">
                    🗑️ 删除
                </button>
            </div>
        `;
        
        historyList.appendChild(item);
        
        // 加载缩略图
        if (thumbnailUrl) {
            loadThumbnail(item.querySelector('.history-thumbnail'), thumbnailUrl);
        } else {
            // 没有diagramID，显示占位图
            const thumbnail = item.querySelector('.history-thumbnail');
            thumbnail.innerHTML = '<div class="history-thumbnail-placeholder">📊<br>无预览</div>';
        }
    });
    
    // 绑定恢复按钮事件
    document.querySelectorAll('.restore-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            handleRestore(e);
        });
    });
    
    // 绑定版本按钮事件
    document.querySelectorAll('.versions-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const historyId = btn.dataset.historyId;
            handleViewVersions(historyId);
        });
    });
    
    // 绑定删除按钮事件
    document.querySelectorAll('.delete-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            handleDeleteHistory(e);
        });
    });
}

// 加载缩略图
function loadThumbnail(container, url) {
    const img = new Image();
    
    img.onload = () => {
        container.innerHTML = '';
        img.style.width = '100%';
        img.style.height = '100%';
        img.style.objectFit = 'contain';
        container.appendChild(img);
    };
    
    img.onerror = () => {
        container.innerHTML = '<div class="history-thumbnail-loading" style="color: #ff6b6b;">加载失败</div>';
    };
    
    img.src = url;
}

// 加载版本列表中的缩略图
function loadVersionThumbnail(container, url) {
    const img = new Image();
    
    img.onload = () => {
        container.innerHTML = '';
        img.style.width = '100%';
        img.style.height = '100%';
        img.style.objectFit = 'contain';
        img.style.borderRadius = '6px';
        container.appendChild(img);
    };
    
    img.onerror = () => {
        container.innerHTML = '<div class="version-thumbnail-loading" style="color: #ff6b6b; font-size: 11px;">加载失败</div>';
    };
    
    img.src = url;
}

// 格式化时间
function formatTime(timeStr) {
    const date = new Date(timeStr);
    const now = new Date();
    const diff = now - date;
    
    // 小于1分钟
    if (diff < 60000) {
        return '刚刚';
    }
    // 小于1小时
    if (diff < 3600000) {
        return Math.floor(diff / 60000) + '分钟前';
    }
    // 小于24小时
    if (diff < 86400000) {
        return Math.floor(diff / 3600000) + '小时前';
    }
    // 小于7天
    if (diff < 604800000) {
        return Math.floor(diff / 86400000) + '天前';
    }
    
    // 否则显示完整日期和时间
    return date.toLocaleString('zh-CN', { 
        year: 'numeric',
        month: '2-digit', 
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

// 恢复历史记录 - 跳转到主页并填充
function handleRestore(e) {
    const btn = e.target;
    const historyId = btn.dataset.id;
    const description = unescapeHtml(btn.dataset.desc);
    const code = unescapeHtml(btn.dataset.code);
    
    // 将数据存储到 sessionStorage（包括historyId用于版本管理）
    sessionStorage.setItem('restoreHistoryId', historyId || '');
    sessionStorage.setItem('restoreDescription', description || '');
    sessionStorage.setItem('restoreCode', code);
    
    // 跳转到主页
    window.location.href = '/index.html';
}

// 删除历史记录
async function handleDeleteHistory(e) {
    const btn = e.target;
    const id = btn.dataset.id;
    
    const confirmed = await customConfirm('确定要删除这条历史记录吗？', '确认删除');
    if (!confirmed) {
        return;
    }
    
    // 显示删除中状态
    const item = btn.closest('.history-item');
    item.style.opacity = '0.5';
    btn.disabled = true;
    
    try {
        const response = await authenticatedFetch('/api/history/delete', {
            method: 'POST',
            headers: getAuthHeaders(),
            body: JSON.stringify({ id: parseInt(id) }),
        });
        
        const data = await response.json();
        
        if (response.ok) {
            // 重新加载历史记录
            loadHistory();
        } else {
            customAlert('删除失败: ' + (data.error || '未知错误'), '错误');
            item.style.opacity = '1';
            btn.disabled = false;
        }
    } catch (error) {
        customAlert('删除失败: ' + error.message, '错误');
        item.style.opacity = '1';
        btn.disabled = false;
    }
}

// HTML转义
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// HTML反转义
function unescapeHtml(html) {
    const div = document.createElement('div');
    div.innerHTML = html;
    return div.textContent;
}

// 查看版本列表
async function handleViewVersions(historyId) {
    try {
        const response = await authenticatedFetch(`/api/history/versions?historyId=${historyId}`);
        const data = await response.json();
        
        if (response.ok && data.versions) {
            showVersionsModal(historyId, data.versions);
        } else {
            customAlert('获取版本列表失败: ' + (data.error || '未知错误'), '错误');
        }
    } catch (error) {
        customAlert('获取版本列表失败: ' + error.message, '错误');
    }
}

// 显示版本列表模态框
function showVersionsModal(historyId, versions) {
    // 创建模态框
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.style.display = 'flex';
    
    modal.innerHTML = `
        <div class="modal-content" style="max-width: 800px; max-height: 80vh; overflow-y: auto;">
            <div class="modal-header">
                <h3>📜 版本列表 (共 ${versions.length} 个版本)</h3>
                <button class="modal-close" onclick="this.closest('.modal').remove()">×</button>
            </div>
            <div class="modal-body">
                <div class="versions-list">
                    ${versions.map((v, index) => `
                        <div class="version-item">
                            <div class="version-header">
                                <span class="version-number">版本 v${v.versionNum}</span>
                                <span class="version-time">${formatTime(v.createdAt)}</span>
                            </div>
                            ${v.name || v.description ? `
                                <div class="version-info">
                                    ${v.name ? `<div class="version-name">📝 ${escapeHtml(v.name)}</div>` : ''}
                                    ${v.description ? `<div class="version-desc">${escapeHtml(v.description)}</div>` : ''}
                                </div>
                            ` : ''}
                            <div class="version-content-wrapper">
                                ${v.diagramID ? `
                                    <div class="version-thumbnail" id="version-thumbnail-${index}">
                                        <div class="version-thumbnail-loading">加载中...</div>
                                    </div>
                                ` : ''}
                                <div class="version-code-preview">
                                    <pre>${escapeHtml(v.mermaidCode.substring(0, 150))}${v.mermaidCode.length > 150 ? '...' : ''}</pre>
                                </div>
                            </div>
                            <div class="version-actions">
                                <button class="version-btn restore-btn" data-id="${historyId}" data-name="${escapeHtml(v.name || '')}" data-desc="${escapeHtml(v.description || '')}" data-code="${escapeHtml(v.mermaidCode)}">
                                    ↩️ 恢复并编辑
                                </button>
                                <button class="version-btn rollback-btn" data-history-id="${historyId}" data-version-id="${v.id}">
                                    🔄 回滚到此版本
                                </button>
                            </div>
                        </div>
                    `).join('')}
                </div>
            </div>
        </div>
    `;
    
    document.body.appendChild(modal);
    
    // 加载版本缩略图
    versions.forEach((v, index) => {
        if (v.diagramID) {
            const thumbnailContainer = modal.querySelector(`#version-thumbnail-${index}`);
            if (thumbnailContainer) {
                const token = getToken();
                const thumbnailUrl = `/api/history/thumbnail?id=${encodeURIComponent(v.diagramID)}${token ? '&token=' + encodeURIComponent(token) : ''}`;
                loadVersionThumbnail(thumbnailContainer, thumbnailUrl);
            }
        }
    });
    
    // 绑定恢复按钮
    modal.querySelectorAll('.restore-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            const historyId = btn.dataset.id;
            const description = unescapeHtml(btn.dataset.desc);
            const code = unescapeHtml(btn.dataset.code);
            sessionStorage.setItem('restoreHistoryId', historyId || '');
            sessionStorage.setItem('restoreDescription', description || '');
            sessionStorage.setItem('restoreCode', code);
            window.location.href = '/index.html';
        });
    });
    
    // 绑定回滚按钮
    modal.querySelectorAll('.rollback-btn').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            const confirmed = await customConfirm('确定要回滚到此版本吗？这将创建一个新版本。', '确认回滚');
            if (!confirmed) {
                return;
            }
            
            const historyId = btn.dataset.historyId;
            const versionId = btn.dataset.versionId;
            
            btn.disabled = true;
            btn.textContent = '回滚中...';
            
            try {
                const response = await authenticatedFetch('/api/history/rollback', {
                    method: 'POST',
                    headers: getAuthHeaders(),
                    body: JSON.stringify({
                        historyId: parseInt(historyId),
                        versionId: parseInt(versionId),
                    }),
                });
                
                const data = await response.json();
                
                if (response.ok) {
                    customAlert('回滚成功！', '成功');
                    modal.remove();
                    loadHistory(); // 重新加载历史记录
                } else {
                    customAlert('回滚失败: ' + (data.error || '未知错误'), '错误');
                    btn.disabled = false;
                    btn.textContent = '🔄 回滚到此版本';
                }
            } catch (error) {
                customAlert('回滚失败: ' + error.message, '错误');
                btn.disabled = false;
                btn.textContent = '🔄 回滚到此版本';
            }
        });
    });
    
    // 点击背景关闭
    modal.addEventListener('click', (e) => {
        if (e.target === modal) {
            modal.remove();
        }
    });
}

