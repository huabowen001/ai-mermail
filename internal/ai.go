package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
)

// AIService 处理AI生成Mermaid代码的服务
type AIService struct {
	apiKey string
	apiURL string
	model  string
	client *http.Client
}

// NewAIService 创建一个新的AI服务实例
func NewAIService() *AIService {
	// 优先使用环境变量，如果没有则使用默认的DeepSeek配置
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY") // 兼容旧的环境变量名
	}
	if apiKey == "" {
		// 使用默认密钥
		apiKey = "sk-5a0e075f8b504c4cb18ba5ed7aea6078"
	}

	apiURL := os.Getenv("AI_API_URL")
	if apiURL == "" {
		apiURL = "https://api.deepseek.com/v1/chat/completions"
	}

	model := os.Getenv("AI_MODEL")
	if model == "" {
		model = "deepseek-chat"
	}

	return &AIService{
		apiKey: apiKey,
		apiURL: apiURL,
		model:  model,
		client: &http.Client{},
	}
}

// OpenAIRequest OpenAI API请求结构
type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// Message OpenAI消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OpenAIResponse OpenAI API响应结构
type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// GenerateMermaid 根据自然语言描述生成Mermaid代码
func (s *AIService) GenerateMermaid(description string) (string, error) {
	// 构建提示词
	systemPrompt := "你是一个Mermaid图表专家。用户会用自然语言描述他们想要的图表，你需要生成对应的Mermaid代码。\n\n" +
		"请遵循以下规则：\n" +
		"1. 只返回Mermaid代码，不要有其他解释文字\n" +
		"2. 不要使用markdown代码块标记（不要用```mermaid）\n" +
		"3. 确保代码语法正确\n" +
		"4. 支持的图表类型包括：flowchart（流程图）、sequenceDiagram（序列图）、classDiagram（类图）、stateDiagram（状态图）、erDiagram（实体关系图）、journey（用户旅程图）、gantt（甘特图）、pie（饼图）、gitGraph（Git图）等\n\n" +
		"示例：\n" +
		"用户输入：\"创建一个简单的流程图，从开始到结束，中间有决策\"\n" +
		"你的输出：\n" +
		"flowchart TD\n" +
		"    Start[开始] --> Decision{决策}\n" +
		"    Decision -->|是| Process1[处理1]\n" +
		"    Decision -->|否| Process2[处理2]\n" +
		"    Process1 --> End[结束]\n" +
		"    Process2 --> End"

	userPrompt := fmt.Sprintf("请根据以下描述生成Mermaid代码：\n\n%s", description)

	// 构建请求
	reqBody := OpenAIRequest{
		Model: s.model,
		Messages: []Message{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 发送请求到AI API
	req, err := http.NewRequest("POST", s.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求AI服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var openAIResp OpenAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w, body: %s", err, string(body))
	}

	// 检查错误
	if openAIResp.Error != nil {
		return "", fmt.Errorf("AI服务返回错误: %s", openAIResp.Error.Message)
	}

	// 检查响应
	if len(openAIResp.Choices) == 0 {
		return "", fmt.Errorf("AI服务未返回结果")
	}

	mermaidCode := strings.TrimSpace(openAIResp.Choices[0].Message.Content)

	// 清理可能的markdown代码块标记
	mermaidCode = strings.TrimPrefix(mermaidCode, "```mermaid")
	mermaidCode = strings.TrimPrefix(mermaidCode, "```")
	mermaidCode = strings.TrimSuffix(mermaidCode, "```")
	mermaidCode = strings.TrimSpace(mermaidCode)

	return mermaidCode, nil
}

// OptimizeMermaid 优化现有的Mermaid代码
func (s *AIService) OptimizeMermaid(originalCode string, optimizeGoal string) (string, error) {
	// 构建提示词
	systemPrompt := "你是一个Mermaid图表专家。用户会提供现有的Mermaid代码，你需要优化和改进这些代码。\n\n" +
		"请遵循以下规则：\n" +
		"1. 只返回优化后的Mermaid代码，不要有其他解释文字\n" +
		"2. 不要使用markdown代码块标记（不要用```mermaid）\n" +
		"3. 确保代码语法正确\n" +
		"4. 保持原有图表的核心逻辑和结构\n" +
		"5. 优化方向包括：\n" +
		"   - 改进代码结构和可读性\n" +
		"   - 优化节点命名和标签\n" +
		"   - 调整布局使其更清晰\n" +
		"   - 添加适当的样式和颜色\n" +
		"   - 改进流程或关系的表达\n" +
		"   - 修复语法错误（如果有）"

	var userPrompt string
	if optimizeGoal != "" {
		userPrompt = fmt.Sprintf("请优化以下Mermaid代码，优化目标：%s\n\n原代码：\n%s", optimizeGoal, originalCode)
	} else {
		userPrompt = fmt.Sprintf("请优化以下Mermaid代码，使其更清晰、更美观、更易读：\n\n%s", originalCode)
	}

	// 构建请求
	reqBody := OpenAIRequest{
		Model: s.model,
		Messages: []Message{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 发送请求到AI API
	req, err := http.NewRequest("POST", s.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求AI服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var openAIResp OpenAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w, body: %s", err, string(body))
	}

	// 检查错误
	if openAIResp.Error != nil {
		return "", fmt.Errorf("AI服务返回错误: %s", openAIResp.Error.Message)
	}

	// 检查响应
	if len(openAIResp.Choices) == 0 {
		return "", fmt.Errorf("AI服务未返回结果")
	}

	mermaidCode := strings.TrimSpace(openAIResp.Choices[0].Message.Content)

	// 清理可能的markdown代码块标记
	mermaidCode = strings.TrimPrefix(mermaidCode, "```mermaid")
	mermaidCode = strings.TrimPrefix(mermaidCode, "```")
	mermaidCode = strings.TrimSuffix(mermaidCode, "```")
	mermaidCode = strings.TrimSpace(mermaidCode)

	return mermaidCode, nil
}
