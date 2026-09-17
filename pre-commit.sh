#!/bin/sh
# DAS-GO pre-commit hook
# 文档：docs/CODE_STYLE.md / CONTRIBUTING.md
# 配置：.golangci.yml
#
# 安装：bash setup-pre-commit.sh
# 卸载：rm .git/hooks/pre-commit

set -e

echo "==> [1/5] gofmt check ..."
UNFORMATTED=$(gofmt -l . | grep -v "^\.git/" || true)
if [ -n "$UNFORMATTED" ]; then
    echo "ERROR: 以下文件 gofmt 不通过："
    echo "$UNFORMATTED"
    echo "请运行：gofmt -w <file>"
    exit 1
fi

echo "==> [2/5] goimports check ..."
if command -v goimports >/dev/null 2>&1; then
    UNIMPORTED=$(goimports -l -local "git.utapp.cn/das-go" . || true)
    if [ -n "$UNIMPORTED" ]; then
        echo "ERROR: 以下文件 import 顺序需调整："
        echo "$UNIMPORTED"
        echo "请运行：goimports -w -local git.utapp.cn/das-go <file>"
        exit 1
    fi
else
    echo "WARN: goimports 未安装，跳过（建议安装：go install golang.org/x/tools/cmd/goimports@latest）"
fi

echo "==> [3/5] go vet ..."
go vet ./... || {
    echo "ERROR: go vet 失败"
    exit 1
    }

echo "==> [4/5] golangci-lint ..."
if ! command -v golangci-lint >/dev/null 2>&1; then
    echo "WARN: golangci-lint 未安装，跳过"
    echo "  安装：https://golangci-lint.run/quick-start/"
else
    # 收集改动的 Go 文件
    CHANGED_FILES=$(git diff --name-only --cached --diff-filter=ACM | grep '\.go$' || true)
    if [ -z "$CHANGED_FILES" ]; then
        echo "No Go files changed, skipping golangci-lint."
    else
        # 按目录分组，避免 typecheck 跨目录错误
        DIRS=$(echo "$CHANGED_FILES" | xargs -n1 dirname | sort -u)
        LINT_FAILED=0
        for dir in $DIRS; do
            echo "  -> linting: $dir"
            golangci-lint run --concurrency=1 "$dir/..." || LINT_FAILED=1
        done
        if [ $LINT_FAILED -ne 0 ]; then
            echo "ERROR: golangci-lint 失败，提交被拒绝"
            exit 1
        fi
    fi
fi

echo "==> [5/5] go build ..."
go build ./... || {
    echo "ERROR: go build 失败"
    exit 1
    }

echo ""
echo "All pre-commit checks passed."
exit 0