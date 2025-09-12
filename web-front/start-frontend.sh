#!/bin/bash

echo "🚀 启动书店管理系统前端..."

# 检查Node.js是否安装
if ! command -v node &> /dev/null; then
    echo "❌ 错误: 未找到Node.js，请先安装Node.js"
    echo "   下载地址: https://nodejs.org/"
    exit 1
fi

# 检查npm是否安装
if ! command -v npm &> /dev/null; then
    echo "❌ 错误: 未找到npm，请先安装npm"
    exit 1
fi

# 显示Node.js和npm版本
echo "📦 Node.js版本: $(node --version)"
echo "📦 npm版本: $(npm --version)"

# 使用国内镜像源加速依赖安装（仅影响当前项目）
echo "🌐 设置 npm 国内镜像源: https://registry.npmmirror.com"
echo "registry=https://registry.npmmirror.com" > .npmrc

# 检查是否已安装依赖
if [ ! -d "node_modules" ]; then
    echo "📥 正在安装依赖包..."
    npm install --registry=https://registry.npmmirror.com
    if [ $? -ne 0 ]; then
        echo "❌ 依赖安装失败"
        exit 1
    fi
    echo "✅ 依赖安装完成"
else
    echo "✅ 依赖已安装"
fi

# 启动开发服务器
echo "🌐 启动开发服务器..."
echo "   前端地址: http://localhost:3000"
echo "   后端代理: http://localhost:8080"
echo ""
echo "按 Ctrl+C 停止服务器"
echo ""

npm start







