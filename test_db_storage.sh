#!/bin/bash

# 测试数据库存储功能

echo "🧪 测试数据库存储功能"
echo "======================="

# 检查应用是否编译
if [ ! -f "./app" ]; then
    echo "❌ 应用未编译，请先运行: go build -o app ./cmd/app/main.go"
    exit 1
fi

# 检查 mermaid-cli
if [ ! -f "./mermaidcli/node_modules/.bin/mmdc" ]; then
    echo "❌ Mermaid CLI 未安装，请先运行: cd mermaidcli && npm install"
    exit 1
fi

echo ""
echo "✅ 准备工作完成"
echo ""

# 创建测试用临时数据库
TEST_DB="./data/test_users.db"
rm -f "$TEST_DB"
mkdir -p ./data

echo "📊 启动测试服务器..."
./app --mermaid=./mermaidcli/node_modules/.bin/mmdc --db="$TEST_DB" --allow-all-origins &
SERVER_PID=$!

# 等待服务器启动
sleep 3

echo ""
echo "🔍 测试基本图表生成..."

# 测试生成SVG
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST 'http://localhost:80/generate' \
  -H 'Content-Type: text/plain' \
  -d 'graph LR
    A-->B
    B-->C')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
if [ "$HTTP_CODE" -eq 200 ]; then
    echo "✅ SVG 生成成功 (HTTP $HTTP_CODE)"
else
    echo "❌ SVG 生成失败 (HTTP $HTTP_CODE)"
fi

# 测试生成PNG
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST 'http://localhost:80/generate?type=png' \
  -H 'Content-Type: text/plain' \
  -d 'graph TD
    Start-->End')

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
if [ "$HTTP_CODE" -eq 200 ]; then
    echo "✅ PNG 生成成功 (HTTP $HTTP_CODE)"
else
    echo "❌ PNG 生成失败 (HTTP $HTTP_CODE)"
fi

echo ""
echo "📊 检查数据库..."

# 检查数据库中的图表数量
COUNT=$(sqlite3 "$TEST_DB" "SELECT COUNT(*) FROM diagram_storage;" 2>/dev/null)
if [ -n "$COUNT" ]; then
    echo "✅ 数据库中有 $COUNT 个图表"
    
    # 显示图表详情
    echo ""
    echo "图表详情:"
    sqlite3 "$TEST_DB" "SELECT id, image_type, length(image_data) as size, created_at FROM diagram_storage;" -header -column 2>/dev/null
else
    echo "❌ 无法查询数据库"
fi

echo ""
echo "🛑 停止测试服务器..."
kill $SERVER_PID
wait $SERVER_PID 2>/dev/null

echo ""
echo "✅ 测试完成！"
echo ""
echo "清理测试数据库: rm $TEST_DB"

