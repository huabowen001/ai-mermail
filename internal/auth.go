package internal

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Session 会话信息
type Session struct {
	Token     string
	UserID    int64
	Username  string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionManager 会话管理器
type SessionManager struct {
	sessions map[string]*Session
	mu       sync.RWMutex
	timeout  time.Duration
}

// NewSessionManager 创建会话管理器
func NewSessionManager(timeout time.Duration) *SessionManager {
	sm := &SessionManager{
		sessions: make(map[string]*Session),
		timeout:  timeout,
	}

	// 启动清理过期session的goroutine
	go sm.cleanupExpiredSessions()

	return sm
}

// CreateSession 创建新会话
func (sm *SessionManager) CreateSession(userID int64, username string) (*Session, error) {
	token, err := generateToken()
	if err != nil {
		return nil, fmt.Errorf("生成token失败: %w", err)
	}

	session := &Session{
		Token:     token,
		UserID:    userID,
		Username:  username,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(sm.timeout),
	}

	sm.mu.Lock()
	sm.sessions[token] = session
	sm.mu.Unlock()

	return session, nil
}

// GetSession 获取会话
func (sm *SessionManager) GetSession(token string) (*Session, bool) {
	sm.mu.RLock()
	session, exists := sm.sessions[token]
	sm.mu.RUnlock()

	if !exists {
		return nil, false
	}

	// 检查是否过期
	if time.Now().After(session.ExpiresAt) {
		sm.DeleteSession(token)
		return nil, false
	}

	// 延长过期时间
	sm.mu.Lock()
	session.ExpiresAt = time.Now().Add(sm.timeout)
	sm.mu.Unlock()

	return session, true
}

// DeleteSession 删除会话
func (sm *SessionManager) DeleteSession(token string) {
	sm.mu.Lock()
	delete(sm.sessions, token)
	sm.mu.Unlock()
}

// cleanupExpiredSessions 清理过期会话
func (sm *SessionManager) cleanupExpiredSessions() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		sm.mu.Lock()
		now := time.Now()
		for token, session := range sm.sessions {
			if now.After(session.ExpiresAt) {
				delete(sm.sessions, token)
			}
		}
		sm.mu.Unlock()
	}
}

// generateToken 生成随机token
func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// JWTClaims JWT 声明
type JWTClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// AuthService 认证服务
type AuthService struct {
	userDB         *UserDB
	sessionManager *SessionManager
	jwtSecret      []byte
}

// NewAuthService 创建认证服务
func NewAuthService(userDB *UserDB, sessionManager *SessionManager) *AuthService {
	// 从环境变量获取 JWT secret，如果没有则使用默认值（生产环境应使用环境变量）
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "mermaid-server-default-secret-key-change-in-production"
	}

	return &AuthService{
		userDB:         userDB,
		sessionManager: sessionManager,
		jwtSecret:      []byte(jwtSecret),
	}
}

// GenerateJWT 生成 JWT token
func (as *AuthService) GenerateJWT(userID int64, username string) (string, error) {
	now := time.Now()
	expiresAt := now.Add(24 * time.Hour) // 24小时过期

	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "mermaid-server",
			Subject:   strconv.FormatInt(userID, 10),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(as.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("生成JWT token失败: %w", err)
	}

	return tokenString, nil
}

// ValidateJWT 验证 JWT token 并返回用户信息
func (as *AuthService) ValidateJWT(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return as.jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("解析JWT token失败: %w", err)
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("无效的JWT token")
	}

	return claims, nil
}

// Register 注册用户
func (as *AuthService) Register(username, email, password string) (*User, error) {
	// 验证输入
	if username == "" || email == "" || password == "" {
		return nil, fmt.Errorf("用户名、邮箱和密码不能为空")
	}

	if len(password) < 6 {
		return nil, fmt.Errorf("密码长度至少6位")
	}

	// 检查用户名是否已存在
	if _, err := as.userDB.GetUserByUsername(username); err == nil {
		return nil, fmt.Errorf("用户名已存在")
	}

	// 检查邮箱是否已存在
	if _, err := as.userDB.GetUserByEmail(email); err == nil {
		return nil, fmt.Errorf("邮箱已被注册")
	}

	// 创建用户
	user, err := as.userDB.CreateUser(username, email, password)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录，返回 JWT token
func (as *AuthService) Login(usernameOrEmail, password string) (string, *User, error) {
	if usernameOrEmail == "" || password == "" {
		return "", nil, fmt.Errorf("用户名/邮箱和密码不能为空")
	}

	// 尝试通过用户名查找
	user, err := as.userDB.GetUserByUsername(usernameOrEmail)
	if err != nil {
		// 尝试通过邮箱查找
		user, err = as.userDB.GetUserByEmail(usernameOrEmail)
		if err != nil {
			return "", nil, fmt.Errorf("用户名或密码错误")
		}
	}

	// 验证密码
	if !as.userDB.VerifyPassword(user, password) {
		return "", nil, fmt.Errorf("用户名或密码错误")
	}

	// 生成 JWT token
	token, err := as.GenerateJWT(user.ID, user.Username)
	if err != nil {
		return "", nil, fmt.Errorf("生成token失败: %w", err)
	}

	return token, user, nil
}

// Logout 用户登出（JWT 是无状态的，这里仅用于兼容）
func (as *AuthService) Logout(token string) {
	// JWT 是无状态的，登出由客户端删除 token
	// 这里保留方法以便未来实现 token 黑名单
}

// GetUserFromRequest 从请求中获取用户信息（从 JWT token）
func (as *AuthService) GetUserFromRequest(r *http.Request) (*JWTClaims, error) {
	// 优先从 Authorization header 获取
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		// 支持 "Bearer <token>" 格式
		const bearerPrefix = "Bearer "
		if len(authHeader) > len(bearerPrefix) && authHeader[:len(bearerPrefix)] == bearerPrefix {
			tokenString := authHeader[len(bearerPrefix):]
			claims, err := as.ValidateJWT(tokenString)
			if err == nil {
				return claims, nil
			}
		}
	}

	// 其次从 URL 参数获取（用于图片加载等场景）
	tokenParam := r.URL.Query().Get("token")
	if tokenParam != "" {
		claims, err := as.ValidateJWT(tokenParam)
		if err == nil {
			return claims, nil
		}
	}

	// 兼容：从 Cookie 获取（用于向后兼容）
	cookie, err := r.Cookie("session_token")
	if err == nil {
		// 检查是否是旧的 session token 格式
		session, exists := as.sessionManager.GetSession(cookie.Value)
		if exists {
			// 旧的 session token，转换为 JWT claims 格式
			return &JWTClaims{
				UserID:   session.UserID,
				Username: session.Username,
			}, nil
		}
		// 尝试将 cookie 值作为 JWT token 解析
		claims, err := as.ValidateJWT(cookie.Value)
		if err == nil {
			return claims, nil
		}
	}

	return nil, errors.New("未找到有效的认证信息")
}
