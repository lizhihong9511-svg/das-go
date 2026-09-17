#!/bin/bash
# DAS-GO 一键安装 pre-commit 检查
# 文档：docs/CODE_STYLE.md
# 配套：.golangci.yml + pre-commit.sh

set -e

echo "==> [1/3] 安装 golangci-lint v2.13.2 ..."
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2
echo "  完成: $(golangci-lint --version)"

echo "==> [2/3] 安装 goimports ..."
go install golang.org/x/tools/cmd/goimports@latest
echo "  完成: $(goimports -h 2>&1 | head -1 || echo OK)"

echo "==> [3/3] 注册 pre-commit hook ..."
if [ ! -d ".git/hooks" ]; then
    echo "ERROR: .git/hooks 不存在，请确认在 git 仓库根目录执行"
    exit 1
fi
cp pre-commit.sh .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
echo "  完成: .git/hooks/pre-commit 已激活"

echo ""
echo "✅ pre-commit 已就绪，下次 git commit 自动触发"
echo ""
echo "手动触发方式："
echo "  git commit --no-verify  # 跳过 hook（紧急情况）"
echo "  bash pre-commit.sh      # 手动跑全量检查"