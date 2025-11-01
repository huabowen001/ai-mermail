// 自定义弹窗组件

// 创建弹窗容器（如果不存在）
function ensureDialogContainer() {
    let container = document.getElementById('dialogContainer');
    if (!container) {
        container = document.createElement('div');
        container.id = 'dialogContainer';
        container.style.cssText = `
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            z-index: 10000;
            pointer-events: none;
        `;
        document.body.appendChild(container);
    }
    return container;
}

// 显示自定义 alert 弹窗
function customAlert(message, title = '提示') {
    return new Promise((resolve) => {
        const container = ensureDialogContainer();
        
        // 创建遮罩层
        const overlay = document.createElement('div');
        overlay.className = 'dialog-overlay';
        overlay.style.cssText = `
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.7);
            display: flex;
            align-items: center;
            justify-content: center;
            z-index: 10001;
            pointer-events: all;
            animation: fadeIn 0.2s ease;
        `;
        
        // 创建弹窗
        const dialog = document.createElement('div');
        dialog.className = 'custom-dialog';
        dialog.style.cssText = `
            background: var(--surface, #1e2946);
            border-radius: 16px;
            width: 90%;
            max-width: 450px;
            box-shadow: 0 0 40px rgba(0, 217, 255, 0.3);
            border: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            overflow: hidden;
            animation: slideDown 0.3s ease;
        `;
        
        // 弹窗头部
        const header = document.createElement('div');
        header.style.cssText = `
            padding: 20px 24px;
            border-bottom: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            background: rgba(0, 0, 0, 0.2);
        `;
        const titleEl = document.createElement('h3');
        titleEl.textContent = title;
        titleEl.style.cssText = `
            margin: 0;
            color: var(--primary-color, #00d9ff);
            font-size: 18px;
            font-weight: 600;
        `;
        header.appendChild(titleEl);
        
        // 弹窗内容
        const body = document.createElement('div');
        body.style.cssText = `
            padding: 24px;
            color: var(--text-primary, #e2e8f0);
            line-height: 1.6;
            font-size: 15px;
        `;
        body.textContent = message;
        
        // 弹窗底部按钮
        const footer = document.createElement('div');
        footer.style.cssText = `
            padding: 20px 24px;
            border-top: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            background: rgba(0, 0, 0, 0.1);
            display: flex;
            justify-content: flex-end;
            gap: 12px;
        `;
        
        const confirmBtn = document.createElement('button');
        confirmBtn.textContent = '确定';
        confirmBtn.style.cssText = `
            padding: 12px 24px;
            border: none;
            border-radius: 8px;
            font-size: 14px;
            font-weight: 600;
            cursor: pointer;
            background: linear-gradient(135deg, var(--primary-color, #00d9ff), var(--secondary-color, #7c3aed));
            color: white;
            transition: all 0.2s ease;
        `;
        confirmBtn.onmouseover = () => {
            confirmBtn.style.transform = 'translateY(-2px)';
            confirmBtn.style.boxShadow = '0 0 20px rgba(0, 217, 255, 0.4)';
        };
        confirmBtn.onmouseout = () => {
            confirmBtn.style.transform = 'translateY(0)';
            confirmBtn.style.boxShadow = 'none';
        };
        confirmBtn.onclick = () => {
            overlay.remove();
            resolve();
        };
        
        footer.appendChild(confirmBtn);
        
        // 组装弹窗
        dialog.appendChild(header);
        dialog.appendChild(body);
        dialog.appendChild(footer);
        overlay.appendChild(dialog);
        container.appendChild(overlay);
        
        // 点击遮罩层关闭（可选）
        overlay.onclick = (e) => {
            if (e.target === overlay) {
                overlay.remove();
                resolve();
            }
        };
        
        // ESC 键关闭
        const escHandler = (e) => {
            if (e.key === 'Escape') {
                overlay.remove();
                document.removeEventListener('keydown', escHandler);
                resolve();
            }
        };
        document.addEventListener('keydown', escHandler);
    });
}

// 显示自定义 confirm 弹窗
function customConfirm(message, title = '确认') {
    return new Promise((resolve) => {
        const container = ensureDialogContainer();
        
        // 创建遮罩层
        const overlay = document.createElement('div');
        overlay.className = 'dialog-overlay';
        overlay.style.cssText = `
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.7);
            display: flex;
            align-items: center;
            justify-content: center;
            z-index: 10001;
            pointer-events: all;
            animation: fadeIn 0.2s ease;
        `;
        
        // 创建弹窗
        const dialog = document.createElement('div');
        dialog.className = 'custom-dialog';
        dialog.style.cssText = `
            background: var(--surface, #1e2946);
            border-radius: 16px;
            width: 90%;
            max-width: 450px;
            box-shadow: 0 0 40px rgba(0, 217, 255, 0.3);
            border: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            overflow: hidden;
            animation: slideDown 0.3s ease;
        `;
        
        // 弹窗头部
        const header = document.createElement('div');
        header.style.cssText = `
            padding: 20px 24px;
            border-bottom: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            background: rgba(0, 0, 0, 0.2);
        `;
        const titleEl = document.createElement('h3');
        titleEl.textContent = title;
        titleEl.style.cssText = `
            margin: 0;
            color: var(--primary-color, #00d9ff);
            font-size: 18px;
            font-weight: 600;
        `;
        header.appendChild(titleEl);
        
        // 弹窗内容
        const body = document.createElement('div');
        body.style.cssText = `
            padding: 24px;
            color: var(--text-primary, #e2e8f0);
            line-height: 1.6;
            font-size: 15px;
        `;
        body.textContent = message;
        
        // 弹窗底部按钮
        const footer = document.createElement('div');
        footer.style.cssText = `
            padding: 20px 24px;
            border-top: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            background: rgba(0, 0, 0, 0.1);
            display: flex;
            justify-content: flex-end;
            gap: 12px;
        `;
        
        const cancelBtn = document.createElement('button');
        cancelBtn.textContent = '取消';
        cancelBtn.style.cssText = `
            padding: 12px 24px;
            border: 1px solid var(--border, rgba(100, 116, 139, 0.35));
            border-radius: 8px;
            font-size: 14px;
            font-weight: 600;
            cursor: pointer;
            background: rgba(0, 0, 0, 0.3);
            color: var(--text-primary, #e2e8f0);
            transition: all 0.2s ease;
        `;
        cancelBtn.onmouseover = () => {
            cancelBtn.style.background = 'rgba(0, 0, 0, 0.4)';
        };
        cancelBtn.onmouseout = () => {
            cancelBtn.style.background = 'rgba(0, 0, 0, 0.3)';
        };
        cancelBtn.onclick = () => {
            overlay.remove();
            resolve(false);
        };
        
        const confirmBtn = document.createElement('button');
        confirmBtn.textContent = '确定';
        confirmBtn.style.cssText = `
            padding: 12px 24px;
            border: none;
            border-radius: 8px;
            font-size: 14px;
            font-weight: 600;
            cursor: pointer;
            background: linear-gradient(135deg, var(--primary-color, #00d9ff), var(--secondary-color, #7c3aed));
            color: white;
            transition: all 0.2s ease;
        `;
        confirmBtn.onmouseover = () => {
            confirmBtn.style.transform = 'translateY(-2px)';
            confirmBtn.style.boxShadow = '0 0 20px rgba(0, 217, 255, 0.4)';
        };
        confirmBtn.onmouseout = () => {
            confirmBtn.style.transform = 'translateY(0)';
            confirmBtn.style.boxShadow = 'none';
        };
        confirmBtn.onclick = () => {
            overlay.remove();
            resolve(true);
        };
        
        footer.appendChild(cancelBtn);
        footer.appendChild(confirmBtn);
        
        // 组装弹窗
        dialog.appendChild(header);
        dialog.appendChild(body);
        dialog.appendChild(footer);
        overlay.appendChild(dialog);
        container.appendChild(overlay);
        
        // 点击遮罩层关闭（返回 false）
        overlay.onclick = (e) => {
            if (e.target === overlay) {
                overlay.remove();
                resolve(false);
            }
        };
        
        // ESC 键关闭（返回 false）
        const escHandler = (e) => {
            if (e.key === 'Escape') {
                overlay.remove();
                document.removeEventListener('keydown', escHandler);
                resolve(false);
            }
        };
        document.addEventListener('keydown', escHandler);
    });
}

// 添加动画样式
if (!document.getElementById('dialogStyles')) {
    const style = document.createElement('style');
    style.id = 'dialogStyles';
    style.textContent = `
        @keyframes fadeIn {
            from {
                opacity: 0;
            }
            to {
                opacity: 1;
            }
        }
        
        @keyframes slideDown {
            from {
                transform: translateY(-20px);
                opacity: 0;
            }
            to {
                transform: translateY(0);
                opacity: 1;
            }
        }
    `;
    document.head.appendChild(style);
}

