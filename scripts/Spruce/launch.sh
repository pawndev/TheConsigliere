#!/bin/sh
CUR_DIR="$(dirname "$0")"
cd "$CUR_DIR"/theconsigliere || exit 1

export CFW=SPRUCE

case "$PLATFORM" in
    "A30" )
        export LD_LIBRARY_PATH="/mnt/SDCARD/spruce/a30/sdl2:$LD_LIBRARY_PATH"
        export LD_LIBRARY_PATH="$CUR_DIR/theconsigliere/lib32/a30:$LD_LIBRARY_PATH"
        export SPRUCE_DEVICE="A30"
        ./theconsigliere32
    ;;
    "Brick" | "SmartPro" | "SmartProS")
        export LD_LIBRARY_PATH="$CUR_DIR/theconsigliere/lib64:$LD_LIBRARY_PATH"
        export SPRUCE_DEVICE="TRIMUI"
        ./theconsigliere64
    ;;
    "Pixel2")
        export LD_LIBRARY_PATH="$CUR_DIR/theconsigliere/lib64:$LD_LIBRARY_PATH"
        export SPRUCE_DEVICE="PIXEL"
        ./theconsigliere64
    ;;
    "Flip" )
        export LD_LIBRARY_PATH="$CUR_DIR/theconsigliere/lib64:$LD_LIBRARY_PATH"
        export SPRUCE_DEVICE="MIYOOFLIP"
        ./theconsigliere64
    ;;
    "MiyooMini" )
        export SDL_VIDEODRIVER=mmiyoo
        export SDL_AUDIODRIVER=mmiyoo
        export EGL_VIDEODRIVER=mmiyoo
        export SDL_MMIYOO_DOUBLE_BUFFER=1
        export IS_MIYOO=1
        export SPRUCE_DEVICE="MIYOOMINI"
        export LD_LIBRARY_PATH="$CUR_DIR/theconsigliere/lib32/miyoo:$LD_LIBRARY_PATH"
        ./theconsigliere32
    ;;
    * )
        echo "Unknown Spruce platform: $PLATFORM" >> theconsigliere.log
    ;;
esac
