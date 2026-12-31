#!/usr/bin/env bash

##############################################
# 项目代码统计脚本
# 用途: 统计项目的代码行数、文件数等信息
# 使用: ./project_stats.sh
##############################################

set -u -o pipefail

PROJECT_NAME="$(basename "$(pwd)")"
DATE_STR="$(date '+%Y年%m月%d日 %H:%M:%S')"

# 全局排除模式（匹配任意层级，用于根目录扫描）
GLOBAL_EXCLUDES=(
  "./.git/*"
  "*/node_modules/*"
  "./logs/*"
  "*/vendor/*"
  "./tmp/*"
  "*/dist/*"
  "*/build/*"
  "./coverage/*"
  "*/.next/*"
  "*/.vite/*"
)

print_header() {
  echo "=========================================="
  echo "      项目代码统计报告"
  echo "=========================================="
  echo "项目: ${PROJECT_NAME}"
  echo "日期: ${DATE_STR}"
  echo "=========================================="
  echo ""
}

# 统计指定目录下的文件数与总行数
# 用法: count_files_and_lines <search_root> [exclude_pattern]... -- <pattern>...
# 示例: count_files_and_lines "./frontend/web" "*/node_modules/*" "*/dist/*" -- "*.ts" "*.tsx"
count_files_and_lines() {
  local search_root="$1"
  shift

  local -a excludes=() patterns=() cmd=() files=()
  local arg

  # 收集排除模式，直到遇到 -- 分隔符
  while [ $# -gt 0 ]; do
    if [ "$1" = "--" ]; then
      shift
      break
    fi
    excludes+=("$1")
    shift
  done
  # 剩余参数全部作为文件名匹配模式
  patterns=("$@")

  if [ ! -d "${search_root}" ]; then
    echo "0 0"
    return
  fi

  cmd=(find "${search_root}" -type f)

  local exclude
  for exclude in ${excludes[@]+"${excludes[@]}"}; do
    cmd+=(! -path "${exclude}")
  done

  local pattern first=1
  for pattern in ${patterns[@]+"${patterns[@]}"}; do
    if [ "${first}" -eq 1 ]; then
      cmd+=(\( -name "${pattern}")
      first=0
    else
      cmd+=(-o -name "${pattern}")
    fi
  done
  cmd+=(\))

  while IFS= read -r -d '' file; do
    files+=("${file}")
  done < <("${cmd[@]}" -print0 2>/dev/null)

  local file_count="${#files[@]}"
  local line_count=0

  if [ "${file_count}" -gt 0 ]; then
    line_count=$(wc -l "${files[@]}" 2>/dev/null | awk 'END {print $1+0}')
  fi

  echo "${file_count} ${line_count}"
}

print_header

# 统计 Go 后端代码（排除 test 目录）
read -r go_files go_lines < <(count_files_and_lines "." "${GLOBAL_EXCLUDES[@]}" "./test/*" -- "*.go")
read -r test_files test_lines < <(count_files_and_lines "./test" -- "*.go")
go_files=$((go_files - test_files))
go_lines=$((go_lines - test_lines))

# 统计 TypeScript/TSX 前端代码（frontend/web，Ant Design Pro）
FRONTEND_EXCLUDES=("*/node_modules/*" "*/dist/*" "*/.next/*" "*/.vite/*")
read -r ts_files ts_lines < <(count_files_and_lines "./frontend/web" "${FRONTEND_EXCLUDES[@]}" -- "*.ts" "*.tsx")

# 统计 CSS/Less 样式文件
read -r css_files css_lines < <(count_files_and_lines "./frontend/web" "${FRONTEND_EXCLUDES[@]}" -- "*.css" "*.less")

# 统计 Flutter 客户端代码（Dart）
read -r dart_files dart_lines < <(count_files_and_lines "./frontend/flutter_application" "*/build/*" "*/.dart_tool/*" -- "*.dart")

# 统计 YAML 配置文件
read -r yaml_files yaml_lines < <(count_files_and_lines "./config" -- "*.yaml" "*.yml")

# 统计 Markdown 文档
read -r md_files md_lines < <(count_files_and_lines "." "${GLOBAL_EXCLUDES[@]}" -- "*.md")

# 显示代码文件统计
echo "┌─────────────────────────────────────────┐"
echo "│          代码文件统计                    │"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "类型" "文件数" "行数"
echo "├─────────────────────────────────────────┤"
printf "│ %-20s %8s %10s │\n" "Go 后端代码" "$go_files" "$go_lines"
printf "│ %-20s %8s %10s │\n" "Go 测试代码" "$test_files" "$test_lines"
printf "│ %-20s %8s %10s │\n" "TypeScript/TSX" "$ts_files" "$ts_lines"
printf "│ %-20s %8s %10s │\n" "CSS/Less 样式" "$css_files" "$css_lines"
printf "│ %-20s %8s %10s │\n" "Flutter (Dart)" "$dart_files" "$dart_lines"
echo "├─────────────────────────────────────────┤"
code_files=$((go_files + test_files + ts_files + css_files + dart_files))
code_lines=$((go_lines + test_lines + ts_lines + css_lines + dart_lines))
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

read -r internal_files internal_lines < <(count_files_and_lines "./internal" "${GLOBAL_EXCLUDES[@]}" -- "*.go")
printf "│ %-20s %8s %10s │\n" "internal/" "$internal_files" "$internal_lines"

read -r pkg_files pkg_lines < <(count_files_and_lines "./pkg" "${GLOBAL_EXCLUDES[@]}" -- "*.go")
printf "│ %-20s %8s %10s │\n" "pkg/" "$pkg_files" "$pkg_lines"

read -r cmd_files cmd_lines < <(count_files_and_lines "./cmd" "${GLOBAL_EXCLUDES[@]}" -- "*.go")
printf "│ %-20s %8s %10s │\n" "cmd/" "$cmd_files" "$cmd_lines"

read -r config_go_files config_go_lines < <(count_files_and_lines "./config" "${GLOBAL_EXCLUDES[@]}" -- "*.go")
printf "│ %-20s %8s %10s │\n" "config/" "$config_go_files" "$config_go_lines"

read -r test_dir_files test_dir_lines < <(count_files_and_lines "./test" -- "*.go")
printf "│ %-20s %8s %10s │\n" "test/" "$test_dir_files" "$test_dir_lines"

echo "└─────────────────────────────────────────┘"
echo ""

# 根据总行数动态判断项目规模
if [ "${total_lines}" -ge 100000 ]; then
  project_scale="大型项目"
elif [ "${total_lines}" -ge 30000 ]; then
  project_scale="中大型项目"
elif [ "${total_lines}" -ge 10000 ]; then
  project_scale="中型项目"
else
  project_scale="小型项目"
fi

# 显示说明信息
echo "=========================================="
echo "📝 说明："
echo "  • 已排除目录/模式: .git, node_modules, logs, vendor, tmp, dist, build, coverage, .next, .vite"
echo "  • 后端代码: Go (${go_files} 文件 / ${go_lines} 行)"
echo "  • Web 前端: frontend/web (${ts_files} 文件 / ${ts_lines} 行)"
echo "  • Flutter 客户端: frontend/flutter_application (${dart_files} 文件 / ${dart_lines} 行)"
echo "  • 项目规模: ${project_scale}"
echo "=========================================="
