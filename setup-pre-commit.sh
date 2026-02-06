#!/bin/bash

# 安装 golangci-lint
echo "Installing golangci-lint..."
go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.47.3
if [ $? -ne 0 ]; then
    echo "Failed to install golangci-lint. Exiting."
    exit 1
fi

# 确保 .git/hooks 目录存在
if [ ! -d ".git/hooks" ]; then
    echo ".git/hooks directory not found. Please ensure this is a Git repository."
    exit 1
fi

# 将 pre-commit.sh 的内容复制到 .git/hooks/pre-commit
echo "Writing pre-commit hook..."
cp pre-commit.sh .git/hooks/pre-commit

# 设置脚本为可执行
echo "Setting pre-commit hook as executable..."
chmod +x .git/hooks/pre-commit

echo "Done."
