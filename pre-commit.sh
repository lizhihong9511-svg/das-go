#!/bin/sh

# 获取改动的 .go 文件
CHANGED_FILES=$(git diff --name-only --cached --diff-filter=ACM | grep '\.go$')

# 如果没有改动的 Go 文件，则跳过 lint 检查
if [ -z "$CHANGED_FILES" ]; then
    echo "No Go files changed, skipping lint check."
    exit 0
fi

# 按目录分组，避免跨目录问题(typechecking error: named files must all be in one directory)
echo "Running golangci-lint on changed files by directory..."
DIRS=$(echo "$CHANGED_FILES" | xargs -n1 dirname | sort -u)

# 对每个目录运行 golangci-lint
LINT_FAILED=0
for dir in $DIRS; do
    echo "Linting directory: $dir"
    golangci-lint run --fix --concurrency=1 "$dir" || LINT_FAILED=1
done

# 如果有 lint 错误，阻止提交
if [ $LINT_FAILED -ne 0 ]; then
    echo "golangci-lint failed, commit aborted."
    exit 1
fi

echo "golangci-lint passed."
exit 0
