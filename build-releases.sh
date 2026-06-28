#!/bin/bash
APP_NAME="slae-solver"
RELEASES_DIR="releases"
echo "🧹 Подготовка директории $RELEASES_DIR..."
rm -rf "$RELEASES_DIR"
mkdir -p "$RELEASES_DIR"
platforms=(
"windows amd64 win64 zip"
"windows 386 win32 zip"
"linux amd64 linux64 tar.gz"
"linux 386 linux32 tar.gz"
"darwin amd64 mac-intel tar.gz"
"darwin arm64 mac-arm tar.gz"
)
for platform in "${platforms[@]}"; do
read -r GOOS GOARCH CUSTOM_NAME ARCH_TYPE <<< "$platform"
echo "Сборка для $GOOS $GOARCH ($CUSTOM_NAME)..."
TARGET_FOLDER="${APP_NAME}-${CUSTOM_NAME}"
TARGET_DIR="${RELEASES_DIR}/${TARGET_FOLDER}"
mkdir -p "$TARGET_DIR"
OUTPUT_NAME="${APP_NAME}"
if [ "$GOOS" = "windows" ]; then
OUTPUT_NAME="${OUTPUT_NAME}.exe"
fi
env GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=0 go build -ldflags="-s -w" -o "${TARGET_DIR}/${OUTPUT_NAME}" .
if [ -d "test-data" ]; then
cp -r "test-data" "${TARGET_DIR}/"
fi
cd "$RELEASES_DIR" || exit
if [ "$ARCH_TYPE" = "zip" ]; then
tar.exe -a -c -f "${TARGET_FOLDER}.zip" "$TARGET_FOLDER"
else
tar -czf "${TARGET_FOLDER}.tar.gz" "$TARGET_FOLDER"
fi
cd ..
echo "Создан архив: ${TARGET_FOLDER}.${ARCH_TYPE}"
done
echo ""
echo "Все сборки успешно завершены! Ищите готовые архивы в папке ./$RELEASES_DIR/"