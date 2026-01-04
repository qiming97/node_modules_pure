#!/bin/bash

# Node Modules Pure - 多平台构建脚本
# 使用方法: ./build.sh

set -e

APP_NAME="node_clean"
VERSION=${VERSION:-"1.0.0"}
OUTPUT_DIR="dist"

echo "🚀 开始构建 $APP_NAME v$VERSION"
echo "================================"

# 清理输出目录
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

# 定义平台
PLATFORMS=(
    "windows/amd64"
    "windows/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "linux/amd64"
    "linux/arm64"
)

# 构建每个平台
for PLATFORM in "${PLATFORMS[@]}"; do
    OS=$(echo $PLATFORM | cut -d'/' -f1)
    ARCH=$(echo $PLATFORM | cut -d'/' -f2)
    
    echo ""
    echo "📦 构建 $OS/$ARCH ..."
    
    # 设置输出文件名
    case $OS in
        windows)
            OUTPUT_NAME="${APP_NAME}-${VERSION}-${OS}-${ARCH}.exe"
            ;;
        darwin)
            OUTPUT_NAME="${APP_NAME}-${VERSION}-${OS}-${ARCH}.app"
            ;;
        linux)
            OUTPUT_NAME="${APP_NAME}-${VERSION}-${OS}-${ARCH}"
            ;;
    esac
    
    # 执行构建
    if wails build -platform "$PLATFORM" -o "$OUTPUT_NAME" 2>/dev/null; then
        echo "  ✅ $OS/$ARCH 构建成功"
        
        # 移动构建产物到 dist 目录
        case $OS in
            windows)
                if [ -f "build/bin/${OUTPUT_NAME}" ]; then
                    mv "build/bin/${OUTPUT_NAME}" "$OUTPUT_DIR/"
                fi
                ;;
            darwin)
                if [ -d "build/bin/${OUTPUT_NAME}" ]; then
                    # 压缩 macOS app
                    cd build/bin
                    zip -r "../../${OUTPUT_DIR}/${APP_NAME}-${VERSION}-${OS}-${ARCH}.zip" "${OUTPUT_NAME}"
                    cd ../..
                    rm -rf "build/bin/${OUTPUT_NAME}"
                fi
                ;;
            linux)
                if [ -f "build/bin/${OUTPUT_NAME}" ]; then
                    mv "build/bin/${OUTPUT_NAME}" "$OUTPUT_DIR/"
                    # 添加执行权限
                    chmod +x "$OUTPUT_DIR/${OUTPUT_NAME}"
                fi
                ;;
        esac
    else
        echo "  ❌ $OS/$ARCH 构建失败"
    fi
done

echo ""
echo "================================"
echo "✨ 构建完成! 输出目录: $OUTPUT_DIR"
echo ""
ls -la "$OUTPUT_DIR"

