#!/bin/bash

# Mermaid Server 启动脚本

echo "🚀 启动 Mermaid Server with AI 功能"
echo "=================================="

# 检查AI API密钥环境变量
if [ -z "$DEEPSEEK_API_KEY" ] && [ -z "$OPENAI_API_KEY" ]; then
    echo ""
    echo "ℹ️  提示: 未设置 DEEPSEEK_API_KEY 环境变量"
    echo ""
    echo "将使用默认的DeepSeek配置。"
    echo ""
    echo "如需使用自己的密钥，请设置环境变量："
    echo ""
    echo "  export DEEPSEEK_API_KEY='your-api-key-here'"
    echo "  ./start.sh"
    echo ""
    echo "或者一次性运行："
    echo ""
    echo "  DEEPSEEK_API_KEY='your-api-key-here' ./start.sh"
    echo ""
    echo "按 Enter 继续使用默认配置..."
    read
fi

# 检查mermaid CLI是否已安装
if [ ! -f "./mermaidcli/node_modules/.bin/mmdc" ]; then
    echo ""
    echo "📦 Mermaid CLI 未找到，正在安装..."
    cd mermaidcli
    npm install
    cd ..
    echo "✅ Mermaid CLI 安装完成"
fi

# 创建必要的目录
mkdir -p ./static
mkdir -p ./data

echo ""
echo "✅ 环境检查完成"
echo ""
echo "🌐 启动服务器..."
echo "   访问地址: http://localhost:80"
echo "   图表存储: 数据库 (./data/users.db)"
echo "   按 Ctrl+C 停止服务器"
echo ""

# 启动服务器
go run cmd/app/main.go \
    --mermaid=./mermaidcli/node_modules/.bin/mmdc \
    --allow-all-origins=true \
    --puppeteer=./mermaidcli/puppeteer-config.json

