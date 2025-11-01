// DOM元素
let naturalLanguageInput;
let mermaidCode;
let generateBtn;
let optimizeBtn;
let copyBtn;
let saveBtn;
let clearInputBtn;
let clearCodeBtn;
let previewArea;
let errorArea;
let usernameDisplay;
let logoutBtn;

// 预览操作元素
let previewActions;
let fullscreenBtn;
let downloadSvgBtn;
let downloadPngBtn;

// 模态框元素
let saveModal;
let modalSaveName;
let modalSaveDescription;
let closeSaveModalBtn;
let cancelSaveBtn;
let confirmSaveBtn;

// 全屏预览元素
let fullscreenModal;
let fullscreenPreviewArea;
let closeFullscreenModalBtn;
let downloadFullscreenSvgBtn;
let downloadFullscreenPngBtn;

// 当前图表URL
let currentImageUrl = '';
let currentImageType = 'svg';

// 当前编辑的历史记录ID（用于版本管理）
let currentHistoryId = null;

// 初始化
document.addEventListener('DOMContentLoaded', () => {
    // 获取DOM元素
    naturalLanguageInput = document.getElementById('naturalLanguageInput');
    mermaidCode = document.getElementById('mermaidCode');
    generateBtn = document.getElementById('generateBtn');
    optimizeBtn = document.getElementById('optimizeBtn');
    copyBtn = document.getElementById('copyBtn');
    saveBtn = document.getElementById('saveBtn');
    clearInputBtn = document.getElementById('clearInputBtn');
    clearCodeBtn = document.getElementById('clearCodeBtn');
    previewArea = document.getElementById('previewArea');
    errorArea = document.getElementById('errorArea');
    usernameDisplay = document.getElementById('username');
    logoutBtn = document.getElementById('logoutBtn');
    
    // 获取预览操作元素
    previewActions = document.getElementById('previewActions');
    fullscreenBtn = document.getElementById('fullscreenBtn');
    downloadSvgBtn = document.getElementById('downloadSvgBtn');
    downloadPngBtn = document.getElementById('downloadPngBtn');
    
    // 获取模态框元素
    saveModal = document.getElementById('saveModal');
    modalSaveName = document.getElementById('modalSaveName');
    modalSaveDescription = document.getElementById('modalSaveDescription');
    closeSaveModalBtn = document.getElementById('closeSaveModal');
    cancelSaveBtn = document.getElementById('cancelSave');
    confirmSaveBtn = document.getElementById('confirmSave');
    
    // 获取全屏预览元素
    fullscreenModal = document.getElementById('fullscreenModal');
    fullscreenPreviewArea = document.getElementById('fullscreenPreviewArea');
    closeFullscreenModalBtn = document.getElementById('closeFullscreenModal');
    downloadFullscreenSvgBtn = document.getElementById('downloadFullscreenSvgBtn');
    downloadFullscreenPngBtn = document.getElementById('downloadFullscreenPngBtn');
    
    console.log('DOM元素加载状态:');
    console.log('saveBtn:', saveBtn);
    console.log('generateBtn:', generateBtn);
    
    // 检查登录状态
    checkLoginStatus();
    
    // 从 sessionStorage 恢复数据（如果有）
    const restoreHistoryId = sessionStorage.getItem('restoreHistoryId');
    const restoreDescription = sessionStorage.getItem('restoreDescription');
    const restoreCode = sessionStorage.getItem('restoreCode');
    
    if (restoreCode) {
        // 如果有historyId，说明是从历史记录恢复的，后续保存时创建新版本
        if (restoreHistoryId) {
            currentHistoryId = parseInt(restoreHistoryId);
            console.log('从历史记录恢复，ID:', currentHistoryId);
        }
        
        naturalLanguageInput.value = restoreDescription || '';
        mermaidCode.value = restoreCode;
        // 清除 sessionStorage
        sessionStorage.removeItem('restoreHistoryId');
        sessionStorage.removeItem('restoreDescription');
        sessionStorage.removeItem('restoreCode');
        // 自动预览
        setTimeout(() => handlePreview(), 300);
    }

    // 绑定事件
    generateBtn.addEventListener('click', handleGenerate);
    optimizeBtn.addEventListener('click', handleOptimize);
    copyBtn.addEventListener('click', handleCopy);
    
    // 优化提示词输入框支持Enter键提交
    const optimizePromptInput = document.getElementById('optimizePrompt');
    if (optimizePromptInput) {
        optimizePromptInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                handleOptimize();
            }
        });
    }
    
    // 清空按钮事件
    if (clearInputBtn) {
        clearInputBtn.addEventListener('click', handleClearInput);
    }
    if (clearCodeBtn) {
        clearCodeBtn.addEventListener('click', handleClearCode);
    }
    
    // 保存按钮事件 - 打开模态框
    if (saveBtn) {
        saveBtn.addEventListener('click', openSaveModal);
        console.log('保存按钮已绑定事件');
    } else {
        console.error('保存按钮未找到');
    }

    // 模态框事件
    if (closeSaveModalBtn) {
        closeSaveModalBtn.addEventListener('click', closeSaveModal);
    } else {
        console.error('关闭按钮未找到');
    }
    if (cancelSaveBtn) {
        cancelSaveBtn.addEventListener('click', closeSaveModal);
    } else {
        console.error('取消按钮未找到');
    }
    if (confirmSaveBtn) {
        confirmSaveBtn.addEventListener('click', handleSave);
    } else {
        console.error('确认保存按钮未找到');
    }

    // 点击模态框背景关闭
    if (saveModal) {
        saveModal.addEventListener('click', (e) => {
            if (e.target === saveModal) {
                closeSaveModal();
            }
        });
    } else {
        console.error('模态框未找到');
    }

    // 预览操作按钮事件
    if (fullscreenBtn) {
        fullscreenBtn.addEventListener('click', openFullscreenModal);
    }
    if (downloadSvgBtn) {
        downloadSvgBtn.addEventListener('click', () => downloadImage('svg'));
    }
    if (downloadPngBtn) {
        downloadPngBtn.addEventListener('click', () => downloadImage('png'));
    }

    // 全屏预览模态框事件
    if (closeFullscreenModalBtn) {
        closeFullscreenModalBtn.addEventListener('click', closeFullscreenModal);
    }
    if (downloadFullscreenSvgBtn) {
        downloadFullscreenSvgBtn.addEventListener('click', () => downloadImage('svg'));
    }
    if (downloadFullscreenPngBtn) {
        downloadFullscreenPngBtn.addEventListener('click', () => downloadImage('png'));
    }
    if (fullscreenModal) {
        fullscreenModal.addEventListener('click', (e) => {
            if (e.target === fullscreenModal) {
                closeFullscreenModal();
            }
        });
    }

    // Mermaid代码输入时自动预览（防抖）
    let debounceTimer;
    mermaidCode.addEventListener('input', () => {
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => {
            if (mermaidCode.value.trim()) {
                handlePreview();
            }
        }, 1000);
    });

    // 回车键快捷键
    naturalLanguageInput.addEventListener('keydown', (e) => {
        if (e.ctrlKey && e.key === 'Enter') {
            handleGenerate();
        }
    });

    mermaidCode.addEventListener('keydown', (e) => {
        if (e.ctrlKey && e.key === 'Enter') {
            handlePreview();
        }
    });
});

// 处理AI生成
async function handleGenerate() {
    const description = naturalLanguageInput.value.trim();
    
    if (!description) {
        showError('请输入自然语言描述');
        return;
    }

    // 显示加载状态
    setLoading(generateBtn, true);
    hideError();

    try {
        const response = await authenticatedFetch('/ai-generate', {
            method: 'POST',
            headers: getAuthHeaders(),
            body: JSON.stringify({ description }),
        });

        const data = await response.json();

        if (data.error) {
            showError('生成失败: ' + data.error);
            return;
        }

        if (data.mermaidCode) {
            mermaidCode.value = data.mermaidCode;
            // AI生成新代码时，清空currentHistoryId，视为新记录
            currentHistoryId = null;
            console.log('AI生成新代码，重置historyId');
            // 自动预览
            setTimeout(() => handlePreview(), 300);
        } else {
            showError('未收到生成的代码');
        }
    } catch (error) {
        showError('请求失败: ' + error.message);
    } finally {
        setLoading(generateBtn, false);
    }
}

// 处理AI优化
async function handleOptimize() {
    const code = mermaidCode.value.trim();
    
    if (!code) {
        showError('请先输入或生成Mermaid代码');
        return;
    }

    // 获取用户输入的优化提示词
    const optimizePromptInput = document.getElementById('optimizePrompt');
    const optimizeGoal = optimizePromptInput ? optimizePromptInput.value.trim() : '';
    
    // 显示加载状态
    setLoading(optimizeBtn, true);
    hideError();

    try {
        const response = await authenticatedFetch('/ai-optimize', {
            method: 'POST',
            headers: getAuthHeaders(),
            body: JSON.stringify({ 
                originalCode: code,
                optimizeGoal: optimizeGoal 
            }),
        });

        const data = await response.json();

        if (data.error) {
            showError('优化失败: ' + data.error);
            return;
        }

        if (data.optimizedCode) {
            mermaidCode.value = data.optimizedCode;
            // AI优化后保持currentHistoryId不变
            console.log('AI优化代码完成');
            // 自动预览
            setTimeout(() => handlePreview(), 300);
        } else {
            showError('未收到优化的代码');
        }
    } catch (error) {
        showError('请求失败: ' + error.message);
    } finally {
        setLoading(optimizeBtn, false);
    }
}

// 处理预览
async function handlePreview() {
    const code = mermaidCode.value.trim();
    
    if (!code) {
        showError('请先输入或生成Mermaid代码');
        // 隐藏操作按钮
        if (previewActions) {
            previewActions.style.display = 'none';
        }
        return;
    }

    hideError();

    try {
        // 编码Mermaid代码
        const encodedCode = encodeURIComponent(code);
        
        // 生成图片URL（默认SVG，添加 token 用于认证）
        const token = getToken();
        const imageUrl = `/generate?data=${encodedCode}&type=svg${token ? '&token=' + encodeURIComponent(token) : ''}`;
        currentImageUrl = imageUrl;
        currentImageType = 'svg';
        
        // 显示预览
        previewArea.innerHTML = `
            <div class="preview-loading">
                <div class="spinner">⏳</div>
                <p>正在生成图表...</p>
            </div>
        `;

        // 创建图片元素
        const img = new Image();
        
        img.onload = () => {
            previewArea.innerHTML = '';
            previewArea.appendChild(img);
            img.classList.add('preview-image', 'fade-in');
            
            // 显示操作按钮
            if (previewActions) {
                previewActions.style.display = 'flex';
            }
            
            // 点击图片打开全屏预览
            img.addEventListener('click', openFullscreenModal);
        };

        img.onerror = () => {
            showError('图表生成失败，请检查Mermaid代码语法是否正确');
            previewArea.innerHTML = `
                <div class="preview-placeholder">
                    <div class="placeholder-icon">❌</div>
                    <p>图表生成失败</p>
                    <p class="placeholder-hint">请检查Mermaid代码语法</p>
                </div>
            `;
            // 隐藏操作按钮
            if (previewActions) {
                previewActions.style.display = 'none';
            }
        };

        img.src = imageUrl;
        
    } catch (error) {
        showError('预览失败: ' + error.message);
        // 隐藏操作按钮
        if (previewActions) {
            previewActions.style.display = 'none';
        }
    }
}

// 复制代码
function handleCopy() {
    const code = mermaidCode.value.trim();
    
    if (!code) {
        showError('没有可复制的代码');
        return;
    }

    navigator.clipboard.writeText(code).then(() => {
        // 显示复制成功提示
        const originalText = copyBtn.textContent;
        copyBtn.textContent = '✅ 已复制';
        copyBtn.classList.add('success');
        
        setTimeout(() => {
            copyBtn.textContent = originalText;
            copyBtn.classList.remove('success');
        }, 2000);
    }).catch(err => {
        showError('复制失败: ' + err.message);
    });
}

// 清空输入
async function handleClearInput() {
    if (!naturalLanguageInput.value.trim()) {
        return;
    }
    
    const confirmed = await customConfirm('确定要清空输入内容吗？', '确认清空');
    if (confirmed) {
        naturalLanguageInput.value = '';
        
        // 显示清空成功提示
        const originalText = clearInputBtn.textContent;
        clearInputBtn.textContent = '✅ 已清空';
        clearInputBtn.classList.add('success');
        
        setTimeout(() => {
            clearInputBtn.textContent = originalText;
            clearInputBtn.classList.remove('success');
        }, 1500);
    }
}

// 清空代码
async function handleClearCode() {
    if (!mermaidCode.value.trim()) {
        return;
    }
    
    const confirmed = await customConfirm('确定要清空代码和预览吗？', '确认清空');
    if (confirmed) {
        mermaidCode.value = '';
        previewArea.innerHTML = `
            <div class="preview-placeholder">
                <div class="placeholder-icon">📊</div>
                <p>图表预览将在这里显示</p>
                <p class="placeholder-hint">输入自然语言描述并点击生成，代码会自动预览</p>
            </div>
        `;
        
        // 隐藏操作按钮
        if (previewActions) {
            previewActions.style.display = 'none';
        }
        
        // 清空当前编辑的历史记录ID
        currentHistoryId = null;
        console.log('已清空代码和预览，重置historyId');
        
        // 显示清空成功提示
        const originalText = clearCodeBtn.textContent;
        clearCodeBtn.textContent = '✅ 已清空';
        clearCodeBtn.classList.add('success');
        
        setTimeout(() => {
            clearCodeBtn.textContent = originalText;
            clearCodeBtn.classList.remove('success');
        }, 1500);
    }
}

// 设置加载状态（通用函数）
function setLoading(button, loading) {
    const btnText = button.querySelector('.btn-text');
    const spinner = button.querySelector('.loading-spinner');
    
    if (loading) {
        btnText.style.display = 'none';
        spinner.style.display = 'inline';
        button.disabled = true;
    } else {
        btnText.style.display = 'inline';
        spinner.style.display = 'none';
        button.disabled = false;
    }
}

// 显示错误
function showError(message) {
    errorArea.textContent = message;
    errorArea.style.display = 'block';
    
    // 3秒后自动隐藏
    setTimeout(() => {
        hideError();
    }, 5000);
}

// 隐藏错误
function hideError() {
    errorArea.style.display = 'none';
}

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
            showError('登出失败，请重试');
        }
    } catch (error) {
        // 即使请求失败，也清除本地 token
        removeToken();
        window.location.href = '/login.html';
    }
}

// 处理保存
async function handleSave() {
    console.log('handleSave 被调用');
    
    if (!confirmSaveBtn) {
        console.error('保存按钮未找到');
        showError('保存功能初始化失败');
        return;
    }
    
    const code = mermaidCode.value.trim();
    
    if (!code) {
        showError('请先生成或输入Mermaid代码');
        return;
    }
    
    // 读取名字和描述（新建记录和新版本都可以输入）
    // 重新获取输入框元素，确保获取到最新的
    const nameInput = document.getElementById('modalSaveName');
    const descInput = document.getElementById('modalSaveDescription');
    
    if (!nameInput || !descInput) {
        console.error('输入框元素未找到:', { nameInput, descInput });
        showError('无法获取输入框，请重新打开保存窗口');
        return;
    }
    
    const name = nameInput.value.trim();
    const description = descInput.value.trim();
    
    console.log('名称:', name);
    console.log('描述:', description);
    console.log('代码长度:', code.length);
    console.log('是否为新版本:', !!currentHistoryId);
    
    // 禁用按钮，显示保存中状态
    const originalText = confirmSaveBtn.textContent;
    confirmSaveBtn.textContent = '保存中...';
    confirmSaveBtn.disabled = true;
    
    console.log('开始发送保存请求');
    
    // 构建请求体
    const requestBody = {
        name: name,
        description: description,
        mermaidCode: code,
    };
    
    // 如果有currentHistoryId，说明是基于现有记录创建新版本
    if (currentHistoryId) {
        requestBody.historyId = currentHistoryId;
        console.log('为记录创建新版本，historyId:', currentHistoryId);
    } else {
        console.log('创建新的历史记录');
    }
    
    try {
        const response = await authenticatedFetch('/api/history/save', {
            method: 'POST',
            headers: getAuthHeaders(),
            body: JSON.stringify(requestBody),
        });
        
        console.log('响应状态:', response.status);
        const data = await response.json();
        console.log('响应数据:', data);
        
        if (response.ok) {
            // 保存成功提示
            console.log('保存成功');
            confirmSaveBtn.textContent = '✅ 已保存';
            confirmSaveBtn.classList.add('success');
            
            // 保存成功后，更新currentHistoryId（无论是新建还是新版本）
            // 这样后续的保存会继续创建该记录的新版本
            if (data.id) {
                currentHistoryId = data.id;
                console.log('已更新currentHistoryId为:', currentHistoryId);
            }
            
            setTimeout(() => {
                closeSaveModal();
                confirmSaveBtn.textContent = originalText;
                confirmSaveBtn.classList.remove('success');
                confirmSaveBtn.disabled = false;
            }, 1000);
        } else {
            console.error('保存失败:', data);
            showError('保存失败: ' + (data.error || '未知错误'));
            confirmSaveBtn.textContent = originalText;
            confirmSaveBtn.disabled = false;
        }
    } catch (error) {
        console.error('保存异常:', error);
        showError('保存失败: ' + error.message);
        confirmSaveBtn.textContent = originalText;
        confirmSaveBtn.disabled = false;
    }
}

// 打开保存模态框
function openSaveModal() {
    console.log('openSaveModal 被调用, currentHistoryId:', currentHistoryId);
    
    if (!saveModal) {
        console.error('模态框元素未找到');
        showError('保存功能初始化失败');
        return;
    }
    
    // 根据是否有currentHistoryId显示不同的UI
    const modalHeader = saveModal.querySelector('.modal-header h3');
    const modalBody = saveModal.querySelector('.modal-body');
    
    console.log('modalHeader:', modalHeader);
    console.log('modalBody:', modalBody);
    
    if (currentHistoryId) {
        // 创建新版本：也可以输入名字和描述
        console.log('显示新版本保存界面');
        modalHeader.textContent = '💾 保存为新版本';
        modalBody.innerHTML = `
            <div class="version-save-info" style="background: rgba(255, 255, 255, 0.05); padding: 16px; border-radius: 8px; margin-bottom: 16px;">
                <p style="margin: 0; font-size: 14px;">📝 将为当前图表创建一个新版本</p>
                <p style="margin: 8px 0 0 0; font-size: 12px; color: #888;">可以选择更新名称和描述，留空则保持原有内容</p>
            </div>
            <div class="form-group">
                <label for="modalSaveName">图表名称（可选）</label>
                <input 
                    type="text" 
                    id="modalSaveName" 
                    placeholder="留空保持原名称"
                    class="modal-input"
                >
            </div>
            <div class="form-group">
                <label for="modalSaveDescription">图表描述（可选）</label>
                <textarea 
                    id="modalSaveDescription" 
                    placeholder="留空保持原描述"
                    rows="3"
                    class="modal-input"
                ></textarea>
            </div>
        `;
    } else {
        // 创建新记录：需要输入名字和描述
        console.log('显示新建记录保存界面');
        modalHeader.textContent = '💾 保存图表';
        modalBody.innerHTML = `
            <div class="form-group">
                <label for="modalSaveName">图表名称</label>
                <input 
                    type="text" 
                    id="modalSaveName" 
                    placeholder="请输入图表名称（可选）"
                    class="modal-input"
                >
            </div>
            <div class="form-group">
                <label for="modalSaveDescription">图表描述</label>
                <textarea 
                    id="modalSaveDescription" 
                    placeholder="请输入图表描述（可选）"
                    rows="3"
                    class="modal-input"
                ></textarea>
            </div>
        `;
    }
    
    // 重新获取输入框引用
    setTimeout(() => {
        modalSaveName = document.getElementById('modalSaveName');
        modalSaveDescription = document.getElementById('modalSaveDescription');
        console.log('重新获取输入框引用:', modalSaveName, modalSaveDescription);
    }, 0);
    
    saveModal.style.display = 'flex';
    console.log('模态框已显示');
}

// 关闭保存模态框
function closeSaveModal() {
    if (saveModal) {
        saveModal.style.display = 'none';
    }
}

// 打开全屏预览
function openFullscreenModal() {
    if (!fullscreenModal || !fullscreenPreviewArea || !currentImageUrl) {
        console.error('全屏预览元素未找到或图片未加载');
        return;
    }
    
    // 创建图片元素
    const img = new Image();
    img.src = currentImageUrl;
    img.style.maxWidth = '100%';
    img.style.maxHeight = '100%';
    img.style.objectFit = 'contain';
    
    fullscreenPreviewArea.innerHTML = '';
    fullscreenPreviewArea.appendChild(img);
    fullscreenModal.style.display = 'flex';
}

// 关闭全屏预览
function closeFullscreenModal() {
    if (fullscreenModal) {
        fullscreenModal.style.display = 'none';
    }
}

// 下载图片
async function downloadImage(type) {
    if (!currentImageUrl) {
        showError('没有可下载的图表');
        return;
    }
    
    const code = mermaidCode.value.trim();
    if (!code) {
        showError('没有可下载的图表');
        return;
    }
    
    try {
        // 编码Mermaid代码
        const encodedCode = encodeURIComponent(code);
        
        // 生成下载URL（添加 token 用于认证）
        const token = getToken();
        const downloadUrl = `/generate?data=${encodedCode}&type=${type}${token ? '&token=' + encodeURIComponent(token) : ''}`;
        
        // 创建隐藏的下载链接
        const link = document.createElement('a');
        link.href = downloadUrl;
        link.download = `mermaid-diagram.${type}`;
        link.style.display = 'none';
        
        // 添加到页面并触发下载
        document.body.appendChild(link);
        link.click();
        
        // 清理
        setTimeout(() => {
            document.body.removeChild(link);
        }, 100);
        
    } catch (error) {
        console.error('下载失败:', error);
        showError('下载失败: ' + error.message);
    }
}
