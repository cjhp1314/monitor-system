#!/bin/bash

# GitHub 仓库推送脚本
# 使用方法: ./push-to-github.sh [仓库名] [用户名]

REPO_NAME=${1:-"monitor-system"}
GITHUB_USER=${2:-""}

echo "==================================="
echo "  GitHub 仓库推送脚本"
echo "==================================="
echo ""

# 检查是否已配置远程仓库
if git remote get-url origin &>/dev/null; then
    echo "✓ 远程仓库已配置:"
    git remote -v
    echo ""
    read -p "是否要推送代码到现有远程仓库? (y/n) " -n 1 -r
    echo ""
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        git branch -M main
        git push -u origin main
        echo ""
        echo "✓ 代码已推送到 GitHub"
        exit 0
    fi
fi

# 如果没有提供用户名，提示输入
if [ -z "$GITHUB_USER" ]; then
    read -p "请输入你的 GitHub 用户名: " GITHUB_USER
fi

if [ -z "$GITHUB_USER" ]; then
    echo "错误: 需要 GitHub 用户名"
    exit 1
fi

echo ""
echo "仓库名: $REPO_NAME"
echo "GitHub 用户: $GITHUB_USER"
echo ""

# 选择仓库类型
read -p "创建公开仓库? (y/n, 默认: y) " -n 1 -r
echo ""
IS_PUBLIC=${REPLY:-y}

# 检查是否有 GitHub CLI
if command -v gh &> /dev/null; then
    echo ""
    echo "检测到 GitHub CLI，使用 gh 创建仓库..."
    echo ""
    
    if [[ $IS_PUBLIC =~ ^[Yy]$ ]]; then
        gh repo create "$REPO_NAME" --public --source=. --remote=origin --push
    else
        gh repo create "$REPO_NAME" --private --source=. --remote=origin --push
    fi
    
    if [ $? -eq 0 ]; then
        echo ""
        echo "✓ 仓库已创建并推送完成!"
        echo "访问: https://github.com/$GITHUB_USER/$REPO_NAME"
        exit 0
    else
        echo ""
        echo "使用 GitHub CLI 创建失败，尝试手动方式..."
        echo ""
    fi
fi

# 手动方式：提示用户在 GitHub 上创建仓库
echo "==================================="
echo "  请按以下步骤操作:"
echo "==================================="
echo ""
echo "1. 访问 https://github.com/new"
echo "2. 仓库名称: $REPO_NAME"
echo "3. 选择" $( [[ $IS_PUBLIC =~ ^[Yy]$ ]] && echo "公开" || echo "私有" )
echo "4. 不要勾选 'Initialize this repository with a README'"
echo "5. 点击 'Create repository'"
echo ""
read -p "完成后按 Enter 继续..." 

echo ""
echo "添加远程仓库并推送..."

# 添加远程仓库
git remote add origin "https://github.com/$GITHUB_USER/$REPO_NAME.git" 2>/dev/null || \
git remote set-url origin "https://github.com/$GITHUB_USER/$REPO_NAME.git"

# 设置主分支名称
git branch -M main

# 推送代码
echo ""
echo "推送代码到 GitHub..."
git push -u origin main

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ 代码已成功推送到 GitHub!"
    echo "访问: https://github.com/$GITHUB_USER/$REPO_NAME"
else
    echo ""
    echo "推送失败。可能的原因:"
    echo "1. 认证失败 - 需要使用 Personal Access Token 作为密码"
    echo "2. 仓库未创建 - 请先在 GitHub 上创建仓库"
    echo ""
    echo "获取 Personal Access Token:"
    echo "https://github.com/settings/tokens"
    echo ""
    echo "手动推送命令:"
    echo "  git remote add origin https://github.com/$GITHUB_USER/$REPO_NAME.git"
    echo "  git branch -M main"
    echo "  git push -u origin main"
fi

