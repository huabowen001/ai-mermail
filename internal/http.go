package internal

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tomwright/grace"
	"github.com/tomwright/gracehttpserverrunner"
)

// NewHTTPRunner returns a grace runner that runs a HTTP server.
func NewHTTPRunner(generator Generator, allowAllOrigins bool, dbPath string, storage *DiagramStorage) grace.Runner {
	// 初始化用户数据库
	userDB, err := NewUserDB(dbPath)
	if err != nil {
		log.Fatalf("初始化用户数据库失败: %v", err)
	}

	// 初始化历史记录数据库
	historyDB, err := NewHistoryDB(userDB.GetDB())
	if err != nil {
		log.Fatalf("初始化历史记录数据库失败: %v", err)
	}

	// 初始化会话管理器和认证服务
	sessionManager := NewSessionManager(24 * time.Hour) // 24小时过期
	authService := NewAuthService(userDB, sessionManager)

	// 初始化AI服务
	aiService := NewAIService()

	// 创建处理器
	httpHandler := generateHTTPHandler(generator, storage)
	aiHandler := aiGenerateHandler(aiService, historyDB)
	aiOptimizeHandler := aiOptimizeHandler(aiService)
	registerHandler := registerHandler(authService)
	loginHandler := loginHandler(authService)
	logoutHandler := logoutHandler(authService)
	userInfoHandler := userInfoHandler(authService)
	historyListHandler := historyListHandler(historyDB, authService)
	historyDeleteHandler := historyDeleteHandler(historyDB, authService)
	historySaveHandler := historySaveHandler(historyDB, authService, generator, storage)
	historyVersionsHandler := historyVersionsHandler(historyDB, authService)
	historyRollbackHandler := historyRollbackHandler(historyDB, authService)

	if allowAllOrigins {
		httpHandler = allowAllOriginsMiddleware(httpHandler)
		aiHandler = allowAllOriginsMiddleware(aiHandler)
		aiOptimizeHandler = allowAllOriginsMiddleware(aiOptimizeHandler)
		registerHandler = allowAllOriginsMiddleware(registerHandler)
		loginHandler = allowAllOriginsMiddleware(loginHandler)
		logoutHandler = allowAllOriginsMiddleware(logoutHandler)
		userInfoHandler = allowAllOriginsMiddleware(userInfoHandler)
		historyListHandler = allowAllOriginsMiddleware(historyListHandler)
		historyDeleteHandler = allowAllOriginsMiddleware(historyDeleteHandler)
		historySaveHandler = allowAllOriginsMiddleware(historySaveHandler)
		historyVersionsHandler = allowAllOriginsMiddleware(historyVersionsHandler)
		historyRollbackHandler = allowAllOriginsMiddleware(historyRollbackHandler)
	}

	// 为需要认证的端点添加认证中间件
	authMiddleware := authenticationMiddleware(authService)
	aiHandler = authMiddleware(aiHandler)
	aiOptimizeHandler = authMiddleware(aiOptimizeHandler)
	httpHandler = authMiddleware(httpHandler)
	historyListHandler = authMiddleware(historyListHandler)
	historyDeleteHandler = authMiddleware(historyDeleteHandler)
	historySaveHandler = authMiddleware(historySaveHandler)
	historyVersionsHandler = authMiddleware(historyVersionsHandler)
	historyRollbackHandler = authMiddleware(historyRollbackHandler)

	r := http.NewServeMux()
	r.Handle("/generate", httpHandler)
	r.Handle("/ai-generate", aiHandler)
	r.Handle("/ai-optimize", aiOptimizeHandler)
	r.Handle("/api/register", registerHandler)
	r.Handle("/api/login", loginHandler)
	r.Handle("/api/logout", logoutHandler)
	r.Handle("/api/user", userInfoHandler)
	r.Handle("/api/history", historyListHandler)
	r.Handle("/api/history/delete", historyDeleteHandler)
	r.Handle("/api/history/save", historySaveHandler)
	r.Handle("/api/history/versions", historyVersionsHandler)
	r.Handle("/api/history/rollback", historyRollbackHandler)
	r.Handle("/api/history/thumbnail", historyThumbnailHandler(storage))

	// 提供静态文件服务
	fs := http.FileServer(http.Dir("./static"))
	r.Handle("/", fs)

	return &gracehttpserverrunner.HTTPServerRunner{
		Server: &http.Server{
			Addr:    ":80",
			Handler: r,
		},
		ShutdownTimeout: time.Second * 5,
	}
}

// allowAllOriginsMiddleware sets appropriate CORS headers to allow requests from any origin.
func allowAllOriginsMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		h.ServeHTTP(w, r)
	})
}

func writeJSON(rw http.ResponseWriter, value interface{}, status int) {
	bytes, err := json.Marshal(value)
	if err != nil {
		panic("could not marshal value: " + err.Error())
	}
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	if _, err := rw.Write(bytes); err != nil {
		panic("could not write bytes to response: " + err.Error())
	}
}

func writeImage(rw http.ResponseWriter, data []byte, status int, imgType string) error {
	switch imgType {
	case "png":
		rw.Header().Set("Content-Type", "image/png")
	case "svg":
		rw.Header().Set("Content-Type", "image/svg+xml")
	default:
		return fmt.Errorf("unhandled image type: %s", imgType)
	}
	rw.WriteHeader(status)
	if _, err := rw.Write(data); err != nil {
		return fmt.Errorf("could not write image bytes: %w", err)
	}
	return nil
}

func writeErr(rw http.ResponseWriter, err error, status int) {
	log.Printf("[%d] %s", status, err)

	writeJSON(rw, map[string]interface{}{
		"error": err,
	}, status)
}

// URLParam is the URL parameter getDiagramFromGET uses to look for data.
const URLParam = "data"

func getDiagramFromGET(r *http.Request, imgType string) (*Diagram, error) {
	if r.Method != http.MethodGet {
		return nil, fmt.Errorf("expected HTTP method GET")
	}

	queryVal := strings.TrimSpace(r.URL.Query().Get(URLParam))
	if queryVal == "" {
		return nil, fmt.Errorf("missing data")
	}
	data, err := url.QueryUnescape(queryVal)
	if err != nil {
		return nil, fmt.Errorf("could not read query param: %s", err)
	}

	// Create a diagram from the description
	d := NewDiagram([]byte(data), imgType)
	return d, nil
}

func getDiagramFromPOST(r *http.Request, imgType string) (*Diagram, error) {
	if r.Method != http.MethodPost {
		return nil, fmt.Errorf("expected HTTP method POST")
	}
	// Get description from request body
	bytes, err := ioutil.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read body: %s", err)
	}

	// Create a diagram from the description
	d := NewDiagram(bytes, imgType)
	return d, nil
}

// URLParamImageType is the query parameter name for specifying image type (svg or png).
const URLParamImageType = "type"

// generateHTTPHandler returns a HTTP handler used to generate a diagram.
func generateHTTPHandler(generator Generator, storage *DiagramStorage) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var diagram *Diagram

		imgType := r.URL.Query().Get(URLParamImageType)

		switch imgType {
		case "png", "svg":
		case "":
			imgType = "svg"
		default:
			writeErr(rw, fmt.Errorf("unsupported image type (%s) use svg or png", imgType), http.StatusBadRequest)
			return
		}

		var err error
		switch r.Method {
		case http.MethodGet:
			diagram, err = getDiagramFromGET(r, imgType)
		case http.MethodPost:
			diagram, err = getDiagramFromPOST(r, imgType)
		default:
			writeErr(rw, fmt.Errorf("unexpected HTTP method %s", r.Method), http.StatusBadRequest)
			return
		}
		if err != nil {
			writeErr(rw, err, http.StatusBadRequest)
			return
		}
		if diagram == nil {
			writeErr(rw, fmt.Errorf("could not create diagram"), http.StatusInternalServerError)
			return
		}

		// Generate the diagram
		if err := generator.Generate(diagram); err != nil {
			writeErr(rw, fmt.Errorf("could not generate diagram: %s", err), http.StatusInternalServerError)
			return
		}

		// 从数据库读取图片数据
		diagramID, err := diagram.ID()
		if err != nil {
			writeErr(rw, fmt.Errorf("could not get diagram ID: %s", err), http.StatusInternalServerError)
			return
		}

		diagramData, err := storage.Get(diagramID)
		if err != nil {
			writeErr(rw, fmt.Errorf("could not read diagram from database: %s", err), http.StatusInternalServerError)
			return
		}
		if diagramData == nil {
			writeErr(rw, fmt.Errorf("diagram not found in database"), http.StatusNotFound)
			return
		}

		if err := writeImage(rw, diagramData.ImageData, http.StatusOK, imgType); err != nil {
			writeErr(rw, fmt.Errorf("could not write diagram: %w", err), http.StatusInternalServerError)
		}
	})
}

// AIGenerateRequest AI生成请求结构
type AIGenerateRequest struct {
	Description string `json:"description"`
}

// AIGenerateResponse AI生成响应结构
type AIGenerateResponse struct {
	MermaidCode string `json:"mermaidCode"`
	Error       string `json:"error,omitempty"`
}

// AIOptimizeRequest AI优化请求结构
type AIOptimizeRequest struct {
	OriginalCode string `json:"originalCode"`
	OptimizeGoal string `json:"optimizeGoal,omitempty"` // 可选的优化目标
}

// AIOptimizeResponse AI优化响应结构
type AIOptimizeResponse struct {
	OptimizedCode string `json:"optimizedCode"`
	Error         string `json:"error,omitempty"`
}

// aiGenerateHandler 处理AI生成Mermaid代码的请求
func aiGenerateHandler(aiService *AIService, historyDB *HistoryDB) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(rw, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		// 读取请求体
		var req AIGenerateRequest
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(rw, AIGenerateResponse{
				Error: "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		// 检查描述是否为空
		if strings.TrimSpace(req.Description) == "" {
			writeJSON(rw, AIGenerateResponse{
				Error: "描述不能为空",
			}, http.StatusBadRequest)
			return
		}

		// 调用AI服务生成Mermaid代码
		mermaidCode, err := aiService.GenerateMermaid(req.Description)
		if err != nil {
			writeJSON(rw, AIGenerateResponse{
				Error: "生成失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 返回生成的Mermaid代码（不再自动保存）
		writeJSON(rw, AIGenerateResponse{
			MermaidCode: mermaidCode,
		}, http.StatusOK)
	})
}

// aiOptimizeHandler 处理AI优化Mermaid代码的请求
func aiOptimizeHandler(aiService *AIService) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(rw, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		// 读取请求体
		var req AIOptimizeRequest
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(rw, AIOptimizeResponse{
				Error: "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		// 检查原始代码是否为空
		if strings.TrimSpace(req.OriginalCode) == "" {
			writeJSON(rw, AIOptimizeResponse{
				Error: "原始代码不能为空",
			}, http.StatusBadRequest)
			return
		}

		// 调用AI服务优化Mermaid代码
		optimizedCode, err := aiService.OptimizeMermaid(req.OriginalCode, req.OptimizeGoal)
		if err != nil {
			writeJSON(rw, AIOptimizeResponse{
				Error: "优化失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 返回优化后的Mermaid代码
		writeJSON(rw, AIOptimizeResponse{
			OptimizedCode: optimizedCode,
		}, http.StatusOK)
	})
}

// authenticationMiddleware 认证中间件（JWT）
func authenticationMiddleware(authService *AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := authService.GetUserFromRequest(r)
			if err != nil {
				writeJSON(w, map[string]interface{}{
					"error": "未登录，请先登录",
				}, http.StatusUnauthorized)
				return
			}

			// 将用户信息存入 header（用于向后兼容现有代码）
			r.Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
			r.Header.Set("X-Username", claims.Username)

			next.ServeHTTP(w, r)
		})
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	UsernameOrEmail string `json:"usernameOrEmail"`
	Password        string `json:"password"`
}

// UserResponse 用户响应
type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// registerHandler 注册处理器
func registerHandler(authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		var req RegisterRequest
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		user, err := authService.Register(req.Username, req.Email, req.Password)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": err.Error(),
			}, http.StatusBadRequest)
			return
		}

		writeJSON(w, map[string]interface{}{
			"message": "注册成功",
			"user": UserResponse{
				ID:       user.ID,
				Username: user.Username,
				Email:    user.Email,
			},
		}, http.StatusOK)
	})
}

// loginHandler 登录处理器（JWT）
func loginHandler(authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		var req LoginRequest
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		token, user, err := authService.Login(req.UsernameOrEmail, req.Password)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": err.Error(),
			}, http.StatusUnauthorized)
			return
		}

		// 返回 JWT token（前端应存储在 localStorage 或 sessionStorage）
		writeJSON(w, map[string]interface{}{
			"message":  "登录成功",
			"token":    token,
			"username": user.Username,
			"userID":   user.ID,
		}, http.StatusOK)
	})
}

// logoutHandler 登出处理器（JWT 无状态，仅返回成功）
func logoutHandler(authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		// JWT 是无状态的，登出由前端删除 token
		// 这里仅返回成功，未来可以实现 token 黑名单机制

		writeJSON(w, map[string]interface{}{
			"message": "登出成功",
		}, http.StatusOK)
	})
}

// userInfoHandler 获取用户信息处理器（JWT）
func userInfoHandler(authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, fmt.Errorf("仅支持GET方法"), http.StatusBadRequest)
			return
		}

		claims, err := authService.GetUserFromRequest(r)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"loggedIn": false,
			}, http.StatusOK)
			return
		}

		writeJSON(w, map[string]interface{}{
			"loggedIn": true,
			"username": claims.Username,
			"userID":   claims.UserID,
		}, http.StatusOK)
	})
}

// HistoryResponse 历史记录响应
type HistoryResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MermaidCode string `json:"mermaidCode"`
	DiagramType string `json:"diagramType"`
	DiagramID   string `json:"diagramID"`
	ParentID    int64  `json:"parentId"`
	VersionNum  int    `json:"versionNum"`
	CreatedAt   string `json:"createdAt"`
}

// historyListHandler 获取历史记录列表
func historyListHandler(historyDB *HistoryDB, authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, fmt.Errorf("仅支持GET方法"), http.StatusBadRequest)
			return
		}

		// 获取用户ID
		userIDStr := r.Header.Get("X-User-ID")
		var userID int64
		fmt.Sscanf(userIDStr, "%d", &userID)

		// 获取限制数量（可选）
		limitStr := r.URL.Query().Get("limit")
		limit := 50
		if limitStr != "" {
			fmt.Sscanf(limitStr, "%d", &limit)
		}

		// 查询历史记录
		histories, err := historyDB.GetHistoryByUserID(userID, limit)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "获取历史记录失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 转换为响应格式
		var response []HistoryResponse
		for _, h := range histories {
			response = append(response, HistoryResponse{
				ID:          h.ID,
				Description: h.Description,
				MermaidCode: h.MermaidCode,
				DiagramType: h.DiagramType,
				DiagramID:   h.DiagramID,
				ParentID:    h.HistoryID,
				VersionNum:  h.VersionNum,
				CreatedAt:   h.CreatedAt.Format(time.RFC3339),
			})
		}

		writeJSON(w, map[string]interface{}{
			"histories": response,
			"count":     len(response),
		}, http.StatusOK)
	})
}

// historyDeleteHandler 删除历史记录
func historyDeleteHandler(historyDB *HistoryDB, authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodDelete {
			writeErr(w, fmt.Errorf("仅支持POST或DELETE方法"), http.StatusBadRequest)
			return
		}

		// 获取用户ID
		userIDStr := r.Header.Get("X-User-ID")
		var userID int64
		fmt.Sscanf(userIDStr, "%d", &userID)

		// 获取要删除的历史记录ID
		var req struct {
			ID int64 `json:"id"`
		}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		// 删除历史记录
		err := historyDB.DeleteHistory(req.ID, userID)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": err.Error(),
			}, http.StatusBadRequest)
			return
		}

		writeJSON(w, map[string]interface{}{
			"message": "删除成功",
		}, http.StatusOK)
	})
}

// historySaveHandler 手动保存历史记录的处理器
func historySaveHandler(historyDB *HistoryDB, authService *AuthService, generator Generator, storage *DiagramStorage) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		// 获取用户ID
		userIDStr := r.Header.Get("X-User-ID")
		var userID int64
		fmt.Sscanf(userIDStr, "%d", &userID)

		// 解析请求
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			MermaidCode string `json:"mermaidCode"`
			HistoryID   *int64 `json:"historyId,omitempty"` // 可选：如果提供则创建新版本，否则创建新记录
		}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		// 检查必填字段
		if strings.TrimSpace(req.MermaidCode) == "" {
			writeJSON(w, map[string]interface{}{
				"error": "Mermaid代码不能为空",
			}, http.StatusBadRequest)
			return
		}

		// 生成图表并存储到数据库
		diagram := NewDiagram([]byte(req.MermaidCode), "svg")
		if err := generator.Generate(diagram); err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "生成图表失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 获取diagram ID
		diagramID, err := diagram.ID()
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "获取图表ID失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 构建完整的描述（名称 + 描述）
		fullDescription := ""
		if req.Name != "" {
			fullDescription = req.Name
		}
		if req.Description != "" {
			if fullDescription != "" {
				fullDescription += " - " + req.Description
			} else {
				fullDescription = req.Description
			}
		}

		// 保存到历史记录
		// 如果提供了historyId，则为该记录创建新版本；否则创建新记录
		diagramType := ExtractDiagramType(req.MermaidCode)
		history, err := historyDB.CreateHistory(userID, fullDescription, req.MermaidCode, diagramType, diagramID, req.HistoryID)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "保存失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		writeJSON(w, map[string]interface{}{
			"message": "保存成功",
			"id":      history.ID,
		}, http.StatusOK)
	})
}

// historyVersionsHandler 获取指定记录的版本列表
func historyVersionsHandler(historyDB *HistoryDB, authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, fmt.Errorf("仅支持GET方法"), http.StatusBadRequest)
			return
		}

		// 获取用户ID
		userIDStr := r.Header.Get("X-User-ID")
		var userID int64
		fmt.Sscanf(userIDStr, "%d", &userID)

		// 获取historyId参数
		historyIDStr := r.URL.Query().Get("historyId")
		var historyID int64
		if historyIDStr == "" {
			writeJSON(w, map[string]interface{}{
				"error": "缺少historyId参数",
			}, http.StatusBadRequest)
			return
		}
		fmt.Sscanf(historyIDStr, "%d", &historyID)

		// 查询版本列表
		versions, err := historyDB.GetVersionsByHistoryID(historyID, userID)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "获取版本列表失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 获取主记录信息
		record, err := historyDB.GetHistoryByID(historyID, userID)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "获取记录信息失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		// 转换为响应格式
		var response []HistoryResponse
		for _, v := range versions {
			response = append(response, HistoryResponse{
				ID:          v.ID,
				Name:        v.Name,
				Description: v.Description,
				MermaidCode: v.MermaidCode,
				DiagramType: record.DiagramType,
				DiagramID:   v.DiagramID,
				ParentID:    v.HistoryID,
				VersionNum:  v.VersionNum,
				CreatedAt:   v.CreatedAt.Format(time.RFC3339),
			})
		}

		writeJSON(w, map[string]interface{}{
			"versions": response,
			"count":    len(response),
		}, http.StatusOK)
	})
}

// historyThumbnailHandler 获取历史记录的缩略图
func historyThumbnailHandler(storage *DiagramStorage) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, fmt.Errorf("仅支持GET方法"), http.StatusBadRequest)
			return
		}

		// 获取 diagram_id
		diagramID := r.URL.Query().Get("id")
		if diagramID == "" {
			writeErr(w, fmt.Errorf("缺少diagram ID"), http.StatusBadRequest)
			return
		}

		// 从数据库读取图片
		diagramData, err := storage.Get(diagramID)
		if err != nil {
			writeErr(w, fmt.Errorf("读取图表失败: %w", err), http.StatusInternalServerError)
			return
		}

		if diagramData == nil {
			writeErr(w, fmt.Errorf("图表不存在"), http.StatusNotFound)
			return
		}

		// 返回图片
		if err := writeImage(w, diagramData.ImageData, http.StatusOK, diagramData.ImageType); err != nil {
			writeErr(w, fmt.Errorf("返回图片失败: %w", err), http.StatusInternalServerError)
		}
	})
}

// historyRollbackHandler 回滚到指定版本
func historyRollbackHandler(historyDB *HistoryDB, authService *AuthService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, fmt.Errorf("仅支持POST方法"), http.StatusBadRequest)
			return
		}

		// 获取用户ID
		userIDStr := r.Header.Get("X-User-ID")
		var userID int64
		fmt.Sscanf(userIDStr, "%d", &userID)

		// 解析请求
		var req struct {
			HistoryID int64 `json:"historyId"`
			VersionID int64 `json:"versionId"`
		}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "无法解析请求: " + err.Error(),
			}, http.StatusBadRequest)
			return
		}

		// 执行回滚
		newHistory, err := historyDB.RollbackToVersion(req.HistoryID, req.VersionID, userID)
		if err != nil {
			writeJSON(w, map[string]interface{}{
				"error": "回滚失败: " + err.Error(),
			}, http.StatusInternalServerError)
			return
		}

		writeJSON(w, map[string]interface{}{
			"message": "回滚成功",
			"history": HistoryResponse{
				ID:          newHistory.ID,
				Description: newHistory.Description,
				MermaidCode: newHistory.MermaidCode,
				DiagramType: newHistory.DiagramType,
				ParentID:    newHistory.HistoryID,
				VersionNum:  newHistory.VersionNum,
				CreatedAt:   newHistory.CreatedAt.Format(time.RFC3339),
			},
		}, http.StatusOK)
	})
}
