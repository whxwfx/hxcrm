#!/bin/bash

##############################################
# 项目代码统计脚本
# 用途: 统计项目的代码行数、文件数等信息
# 使用: ./scripts/project_stats.sh
##############################################

echo "=========================================="
echo "      项目代码统计报告"
echo "=========================================="
echo "项目: hxgoai"
echo "日期: $(date '+%Y年%m月%d日 %H:%M:%S')"
echo "=========================================="
echo ""

# 统计 Go 后端代码（排除 test 目录）
go_files=$(find . -name "*.go" ! -path "./node_modules/*" ! -path "./logs/*" ! -path "./.git/*" ! -path "./test/*" -type f | wc -l | tr -d ' ')
go_lines=$(find . -name "*.go" ! -path "./node_modules/*" ! -path "./logs/*" ! -path "./.git/*" ! -path "./test/*" -type f -print0 | xargs -0 cat | wc -l | tr -d ' ')

# 统计 Go 测试代码
test_files=$(find ./test -name "*.go" -type f 2>/dev/null | wc -l | tr -d ' ')
test_lines=$(find ./test -name "*.go" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')

# 统计 TypeScript/TSX 前端代码
ts_files=$(find ./web -type f \( -name "*.ts" -o -name "*.tsx" \) ! -path "*/node_modules/*" ! -path "*/.next/*" 2>/dev/null | wc -l | tr -d ' ')
ts_lines=$(find ./web -type f \( -name "*.ts" -o -name "*.tsx" \) ! -path "*/node_modules/*" ! -path "*/.next/*" 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')

# 统计 CSS 样式文件
css_files=$(find ./web -name "*.css" ! -path "*/node_modules/*" -type f 2>/dev/null | wc -l | tr -d ' ')
css_lines=$(find ./web -name "*.css" ! -path "*/node_modules/*" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')

# 统计 YAML 配置文件
yaml_files=$(find ./config -type f \( -name "*.yaml" -o -name "*.yml" \) 2>/dev/null | wc -l | tr -d ' ')
yaml_lines=$(find ./config -type f \( -name "*.yaml" -o -name "*.yml" \) 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')

# 统计 Markdown 文档
md_files=$(find . -name "*.md" ! -path "*/node_modules/*" ! -path "./logs/*" ! -path "./.git/*" -type f 2>/dev/null | wc -l | tr -d ' ')
md_lines=$(find . -name "*.md" ! -path "*/node_modules/*" ! -path "./logs/*" ! -path "./.git/*" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')

# 显示代码文件统计
echo "┌─────────────────────────────────────────┐"
echo "│          代码文件统计                    │"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "类型" "文件数" "行数"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "Go 后端代码" "$go_files" "$go_lines"
printf "│ %-20s %8s %10s │\n" "Go 测试代码" "$test_files" "$test_lines"
printf "│ %-20s %8s %10s │\n" "TypeScript/TSX" "$ts_files" "$ts_lines"
printf "│ %-20s %8s %10s │\n" "CSS 样式" "$css_files" "$css_lines"
echo "├─────────────────────────────────────────┤"
code_files=$((go_files + test_files + ts_files + css_files))
code_lines=$((go_lines + test_lines + ts_lines + css_lines))
printf "│ %-20s %8s %10s │\n" "代码小计" "$code_files" "$code_lines"
echo "└─────────────────────────────────────────┘"
echo ""

# 显示配置和文档统计
echo "┌─────────────────────────────────────────┐"
echo "│        配置和文档统计                    │"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "类型" "文件数" "行数"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "YAML 配置" "$yaml_files" "$yaml_lines"
printf "│ %-20s %8s %10s │\n" "Markdown 文档" "$md_files" "$md_lines"
echo "├─────────────────────────────────────────┤"
config_doc_files=$((yaml_files + md_files))
config_doc_lines=$((yaml_lines + md_lines))
printf "│ %-20s %8s %10s │\n" "配置文档小计" "$config_doc_files" "$config_doc_lines"
echo "└─────────────────────────────────────────┘"
echo ""

# 显示项目总计
echo "┌─────────────────────────────────────────┐"
echo "│            项目总计                      │"
echo "├─────────────────────────────────────────┤"
total_files=$((code_files + config_doc_files))
total_lines=$((code_lines + config_doc_lines))
printf "│ %-20s %8s %10s │\n" "总计" "$total_files" "$total_lines"
echo "└─────────────────────────────────────────┘"
echo ""

# 显示主要目录分布（Go 代码）
echo "┌─────────────────────────────────────────┐"
echo "│        主要目录分布 (Go)                 │"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "目录" "文件数" "行数"
echo "├─────────────────────────────────────────┤"

internal_files=$(find ./internal -name "*.go" -type f 2>/dev/null | wc -l | tr -d ' ')
internal_lines=$(find ./internal -name "*.go" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')
printf "│ %-20s %8s %10s │\n" "internal/" "$internal_files" "$internal_lines"

pkg_files=$(find ./pkg -name "*.go" -type f 2>/dev/null | wc -l | tr -d ' ')
pkg_lines=$(find ./pkg -name "*.go" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')
printf "│ %-20s %8s %10s │\n" "pkg/" "$pkg_files" "$pkg_lines"

cmd_files=$(find ./cmd -name "*.go" -type f 2>/dev/null | wc -l | tr -d ' ')
cmd_lines=$(find ./cmd -name "*.go" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')
printf "│ %-20s %8s %10s │\n" "cmd/" "$cmd_files" "$cmd_lines"

config_go_files=$(find ./config -name "*.go" -type f 2>/dev/null | wc -l | tr -d ' ')
config_go_lines=$(find ./config -name "*.go" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')
printf "│ %-20s %8s %10s │\n" "config/" "$config_go_files" "$config_go_lines"

test_dir_files=$(find ./test -name "*.go" -type f 2>/dev/null | wc -l | tr -d ' ')
test_dir_lines=$(find ./test -name "*.go" -type f 2>/dev/null -print0 | xargs -0 cat 2>/dev/null | wc -l | tr -d ' ')
printf "│ %-20s %8s %10s │\n" "test/" "$test_dir_files" "$test_dir_lines"

echo "└─────────────────────────────────────────┘"
echo ""

# 显示说明信息
echo "=========================================="
echo "📝 说明："
echo "  • 已排除目录: node_modules, logs, .git"
echo "  • Go 代码文件: $go_files 个，共 $go_lines 行"
echo "  • 前端代码文件: $ts_files 个，共 $ts_lines 行"
echo "  • 项目规模: 中大型项目"
echo "=========================================="

