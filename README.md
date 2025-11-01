# mermaid-server

Use mermaid-js to generate diagrams in a HTTP endpoint.

While this currently serves the diagrams via HTTP, it could easily be manipulated to server diagrams via other means.

## ✨ 新功能：AI智能生成

现在支持通过**自然语言描述**自动生成Mermaid图表！

### 🎯 核心特性

- 🤖 **AI驱动** - 使用DeepSeek AI模型理解自然语言并生成专业图表代码
- 🎨 **实时预览** - 自动生成SVG/PNG图表并即时显示
- 📝 **可编辑** - 支持手动调整AI生成的代码
- 🌐 **Web界面** - 现代化、响应式的用户界面
- 🚀 **快速上手** - 内置示例模板，一键生成，默认配置即可使用

### 🚀 快速开始

```bash
# 直接运行启动脚本（已包含默认DeepSeek配置）
./start.sh

# 访问 http://localhost:80
```

**可选：使用自己的API密钥**
```bash
# 设置DeepSeek API密钥
export DEEPSEEK_API_KEY="your-deepseek-api-key"
./start.sh

# 或使用其他AI服务（如OpenAI）
export OPENAI_API_KEY="your-openai-api-key"
export AI_API_URL="https://api.openai.com/v1/chat/completions"
export AI_MODEL="gpt-3.5-turbo"
./start.sh
```

📖 **详细文档**: 
- [快速入门指南](QUICKSTART.md) - 5分钟上手
- [完整功能说明](AI_FEATURE.md) - 详细文档

### 💡 使用示例

**输入自然语言**:
```
创建一个用户登录流程图，包含输入账号密码、验证、成功和失败处理
```

**AI自动生成**:
```mermaid
flowchart TD
    Start[开始] --> Input[输入账号密码]
    Input --> Validate{验证}
    Validate -->|成功| Success[登录成功]
    Validate -->|失败| Retry[重试]
    Retry --> Input
    Success --> End[结束]
```

**自动预览** - 图表立即显示在界面上！

---

## Basic usage

### Docker

Run the container:
```
docker run -d --name mermaid-server -p 80:80 tomwright/mermaid-server:latest
```

### Manually as a go command

Start the HTTP server:
```
go run cmd/app/main.go --mermaid=./mermaidcli/node_modules/.bin/mmdc
```

**注意**: 从 v2.4 开始，图表数据存储在数据库中，不再需要 `--in` 和 `--out` 参数。
详见 [数据库存储更新说明](DATABASE_STORAGE_UPDATE.md)

### Diagram creation

Use the query param 'type' to change between 'png' and 'svg' defaults to 'svg'.

#### POST

Send a CURL request to generate a diagram via `POST`:
```
curl --location --request POST 'http://localhost:80/generate' \
--header 'Content-Type: text/plain' \
--data-raw 'graph LR

    A-->B
    B-->C
    C-->D
    C-->F
'
```

#### GET

Send a CURL request to generate a diagram via `GET`... send in url encoded data under the `data` query param:
```
curl --location --request GET 'http://localhost:80/generate?data=graph%20LR%0A%0A%20%20%20%20A--%3EB%0A%20%20%20%20B--%3EC%0A%20%20%20%20C--%3ED%0A%20%20%20%20C--%3EF%0A'
```

![Example request in Postman](example.png "Example request in Postman")

### Storage & Caching

- **存储**: 所有图表数据存储在 SQLite 数据库 (`./data/users.db`) 中
- **缓存**: 内存缓存加速访问，每次访问会更新最后使用时间
- **清理**: 自动清理 30 天未使用的图表数据
- **迁移**: 如需从文件存储迁移，详见 [数据库存储更新说明](DATABASE_STORAGE_UPDATE.md)
 
