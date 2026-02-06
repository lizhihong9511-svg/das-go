@echo off
:: 安装 golangci-lint
echo Installing golangci-lint...
go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.47.3
if %ERRORLEVEL% neq 0 (
    echo Failed to install golangci-lint. Exiting.
    exit /b 1
)

:: 确保 .git/hooks 目录存在
if not exist .git\hooks (
    echo ".git/hooks directory not found. Please ensure this is a Git repository."
    exit /b 1
)

:: 将 pre-commit.sh 的内容复制到 .git/hooks/pre-commit
echo Writing pre-commit hook...
copy /Y pre-commit.sh .git\hooks\pre-commit

:: 设置脚本为可执行
echo Setting pre-commit hook as executable...
attrib +x .git\hooks\pre-commit

echo Done.
