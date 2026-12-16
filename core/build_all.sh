#!/bin/bash

# 1. 빌드 및 푸시를 진행할 대상 디렉토리 배열
TARGET_DIRS=(
    "communicator"
    "deployManager"
    "imageMaker"
    "imagePusher"
    "serviceManager"
    "telegramBotCommander"
    "workspaceChecker"
)

# 현재 실행 중인 루트 디렉토리 경로 저장
BASE_DIR=$(pwd)

# 2. 배열을 순회하며 작업 수행
for dir in "${TARGET_DIRS[@]}"; do
    echo "=================================================="
    echo "🚀 처리 시작: $dir"
    echo "=================================================="

    # 해당 디렉토리가 존재하는지 검사
    if [ -d "$dir" ]; then
        # 디렉토리 이동 (실패 시 즉시 스크립트 종료)
        cd "$dir" || { echo "❌ [$dir] 디렉토리 이동 실패"; exit 1; }

        # make build && make push-image 실행
        if make build && make push-image; then
            echo "✅ [$dir] 빌드 및 이미지 푸시 성공!"
        else
            echo "❌ [$dir] 작업 중 에러가 발생하여 스크립트를 중단합니다."
            exit 1
        fi

        # 작업 완료 후 원래 디렉토리로 복귀
        cd "$BASE_DIR" || exit 1
    else
        echo "⚠️ [$dir] 디렉토리를 찾을 수 없어 건너뜁니다."
    fi
    
    echo "" # 출력 가독성을 위한 빈 줄
done

echo "🎉 모든 컴포넌트의 빌드 및 푸시가 완료되었습니다!"
