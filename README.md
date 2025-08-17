# Binance KOL Article Analyzer

基于 Binance KOL 广场的文章聚合和分析工具。

## 功能特点

- 抓取指定 KOL 最近两天发布的文章
- 支持配置多个 KOL 主页链接
- 实时显示数据抓取进度
- 支持 AI 分析（ChatGPT/Deepseek）
- 支持导出数据到 Excel
- 临时数据存储，减少存储负担

## 系统要求

- Go 1.21 或更高版本
- Chrome/Chromium (用于网页抓取)

## 安装和运行

1. 克隆项目：
```bash
git clone https://github.com/yourusername/CurrencyTools.git
cd CurrencyTools
```

2. 安装依赖：
```bash
go mod download
```

3. 配置：
- 复制 `config/config.yaml.example` 到 `config/config.yaml`
- 编辑配置文件，设置 AI API 密钥和其他参数

4. 运行：
- Linux/Mac: `./start.sh`
- Windows: 双击 `start.exe`

## 配置说明

配置文件位于 `config/config.yaml`：

```yaml
server:
  port: 8080  # Web服务端口

scraper:
  max_days: 2  # 最大抓取天数
  kol_profiles:  # 默认KOL主页列表
    - https://www.binance.com/zh-CN/square/profile/square-creator-88888888

ai:
  provider: chatgpt  # 或 deepseek
  api_key: ""  # AI API密钥
  api_endpoint: ""  # AI API端点
```

## 使用说明

1. 启动程序后，访问 http://localhost:8080
2. 在文本框中输入要监控的 KOL 主页链接（每行一个）
3. 点击"开始抓取"按钮
4. 等待抓取完成，查看结果
5. 可以选择使用 AI 分析文章或导出到 Excel

## 注意事项

- 程序每次抓取都会覆盖之前的记录
- 确保有足够的磁盘空间用于临时存储
- AI 分析需要配置有效的 API 密钥
