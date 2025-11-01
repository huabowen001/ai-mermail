// 认证工具 - JWT Token 管理

const TOKEN_KEY = 'jwt_token';
const USERNAME_KEY = 'username';
const USERID_KEY = 'userID';

// 获取 JWT Token
function getToken() {
    return localStorage.getItem(TOKEN_KEY);
}

// 保存 JWT Token
function saveToken(token, username, userID) {
    localStorage.setItem(TOKEN_KEY, token);
    if (username) {
        localStorage.setItem(USERNAME_KEY, username);
    }
    if (userID) {
        localStorage.setItem(USERID_KEY, userID);
    }
}

// 删除 JWT Token
function removeToken() {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USERNAME_KEY);
    localStorage.removeItem(USERID_KEY);
}

// 获取用户名
function getUsername() {
    return localStorage.getItem(USERNAME_KEY) || '';
}

// 获取用户ID
function getUserID() {
    return localStorage.getItem(USERID_KEY) || '';
}

// 检查是否已登录
function isLoggedIn() {
    return getToken() !== null;
}

// 获取认证 Header（用于 fetch 请求）
function getAuthHeaders() {
    const token = getToken();
    const headers = {
        'Content-Type': 'application/json',
    };
    
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    
    return headers;
}

// 封装 fetch 请求，自动添加认证 header
async function authenticatedFetch(url, options = {}) {
    const token = getToken();
    
    // 合并 headers
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers,
    };
    
    // 添加 Authorization header
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    
    // 合并选项
    const fetchOptions = {
        ...options,
        headers: headers,
    };
    
    const response = await fetch(url, fetchOptions);
    
    // 如果是 401 未授权，清除 token 并跳转到登录页
    if (response.status === 401) {
        removeToken();
        if (window.location.pathname !== '/login.html') {
            window.location.href = '/login.html';
        }
        throw new Error('未登录或登录已过期');
    }
    
    return response;
}

