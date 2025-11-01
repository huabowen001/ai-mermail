#!/bin/bash

# AI功能测试脚本

echo "🧪 测试 AI Mermaid 生成功能"
echo "=========================="
echo ""

# 检查服务器是否运行
if ! curl -s http://localhost:80 > /dev/null; then
    echo "❌ 错误: 服务器未运行"
    echo "请先启动服务器: ./start.sh"
    exit 1
fi

echo "✅ 服务器正在运行"
echo ""

# 测试AI生成端点
echo "📝 测试AI生成..."
echo "描述: 创建一个简单的流程图"
echo ""

RESPONSE=$(curl -s -X POST http://localhost:80/ai-generate \
    -H "Content-Type: application/json" \
    -d '{"description": "创建一个简单的流程图，从开始到结束，中间包含一个判断"}')

echo "响应:"
echo "$RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$RESPONSE"
echo ""

# 检查是否包含错误
if echo "$RESPONSE" | grep -q '"error"'; then
    echo "⚠️  AI生成返回错误，请检查："
    echo "  1. OPENAI_API_KEY 是否设置正确"
    echo "  2. API密钥是否有效"
    echo "  3. 网络连接是否正常"
else
    echo "✅ AI生成测试通过"
fi

echo ""
echo "🌐 打开浏览器访问: http://localhost:80"
echo "   在Web界面中测试完整功能"

