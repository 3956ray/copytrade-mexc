# MEXC跟单交易系统

这是一个基于MEXC交易所的量化跟单交易系统MVP，允许用户跟随主交易员的合约交易操作。

## 系统架构

- **前端**: React + Semantic UI React
- **后端**: Go语言
- **数据库**: MongoDB  
- **部署**: AWS EC2 (44.222.72.105)

## 功能特性

- 主交易员开仓20%，跟随者也会开仓其合约资金的20%
- 主交易员平仓，跟随者按相同比例平仓
- 实时同步交易信号
- 安全的API密钥管理
- 交易历史记录

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 16+
- MongoDB 4.4+

### 安装依赖

```bash
# 后端依赖
cd backend
go mod tidy

# 前端依赖  
cd frontend
npm install
```

### 配置

1. 复制配置文件模板：
```bash
cp backend/config/config.example.yaml backend/config/config.yaml
```

2. 填写MEXC API配置和MongoDB连接信息

### 运行

```bash
# 启动后端
cd backend
go run main.go

# 启动前端
cd frontend  
npm start
```

## API文档

详见 `/docs/api.md`

## 部署指南

详见 `/docs/deployment.md`

## 免责声明

此系统仅用于学习和测试目的。量化交易存在风险，请谨慎使用真实资金。