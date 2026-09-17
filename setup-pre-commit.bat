@echo off
:: DAS-GO 一键安装 pre-commit 检查（Windows 版）
:: 文档：docs/CODE_STYLE.md
:: 配套：.golangci.yml + pre-commit.sh

setlocal

echo ==^> [1/3] 安装 golangci-lint v2.13.2 ...
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2
if %ERRORLEVEL% neq 0 (
    echo Failed to install golangci-lint. Exiting.
    exit /b 1
)

echo ==^> [2/3] 安装 goimports ...
go install golang.org/x/tools/cmd/goimports@latest
if %ERRORLEVEL% neq 0 (
    echo Failed to install goimports. Exiting.
    exit /b 1
)

echo ==^> [3/3] 注册 pre-commit hook ...
if not exist .git\hooks (
    echo .git\hooks 不存在，请确认在 git 仓库根目录执行
    exit /b 1
)
copy /Y pre-commit.sh .git\hooks\pre-commit >nul
echo   pre-commit hook 已激活

echo.
echo ✅ pre-commit 已就绪，下次 git commit 自动触发
echo.
echo 手动触发：
echo   git commit --no-verify    :: 跳过 hook（紧急）
echo   bash pre-commit.sh         :: 全量检查
echo.
endlocal