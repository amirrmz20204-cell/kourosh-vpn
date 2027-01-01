#!/usr/bin/env bash
# Builds the Kourosh Android APK without Gradle, using only Android SDK
# build-tools, the JDK and the NDK (for the Go core as a c-shared library).
#
# Required environment:
#   ANDROID_HOME       Android SDK with build-tools;34.0.0 and platforms;android-34
#   ANDROID_NDK_HOME   NDK r27 (or similar)
#   JAVA_HOME          JDK 17
#   Go 1.26+           (GOTOOLCHAIN=auto works)
#
# Signing (key stays outside the repository):
#   KEYSTORE  path to the keystore (default ~/.kourosh-keys/release.jks)
#   KEY_ALIAS key alias (default kourosh)
#   KS_PASS   store/key password (required; never commit it)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ANDROID_HOME="${ANDROID_HOME:?set ANDROID_HOME}"
NDK="${ANDROID_NDK_HOME:?set ANDROID_NDK_HOME}"
BT="$ANDROID_HOME/build-tools/34.0.0"
PLATFORM="$ANDROID_HOME/platforms/android-34/android.jar"
OUT="${OUT:-$ROOT/dist}"
BUILD="${BUILD_DIR:-/tmp/kourosh-android-build}"
KEYSTORE="${KEYSTORE:-$HOME/.kourosh-keys/release.jks}"
KEY_ALIAS="${KEY_ALIAS:-kourosh}"
TC="$NDK/toolchains/llvm/prebuilt/linux-x86_64"
export PATH="$JAVA_HOME/bin:$PATH"

if [ -f "$ROOT/assets/make_icons.py" ]; then python3 "$ROOT/assets/make_icons.py" >/dev/null 2>&1 || echo "icon generation skipped (install Pillow)"; fi

rm -rf "$BUILD"
mkdir -p "$OUT" "$BUILD/classes" "$BUILD/gen" "$BUILD/apk/lib/arm64-v8a" "$BUILD/apk/lib/armeabi-v7a"

echo "== 1/6 build Go core (arm64-v8a) =="
(cd "$ROOT/core" && CGO_ENABLED=1 GOOS=android GOARCH=arm64 \
  CC="$TC/bin/aarch64-linux-android24-clang" \
  go build -buildmode=c-shared -ldflags "-s -w" \
  -o "$BUILD/apk/lib/arm64-v8a/libkourosh.so" ./cmd/kourosh-android)

echo "== 1b/6 build Go core (armeabi-v7a) =="
if (cd "$ROOT/core" && CGO_ENABLED=1 GOOS=android GOARCH=arm GOARM=7 \
  CC="$TC/bin/armv7a-linux-androideabi24-clang" \
  go build -buildmode=c-shared -ldflags "-s -w" \
  -o "$BUILD/apk/lib/armeabi-v7a/libkourosh.so" ./cmd/kourosh-android); then
  echo "armeabi-v7a built"
else
  echo "armeabi-v7a build failed; continuing with arm64-v8a only"
  rm -rf "$BUILD/apk/lib/armeabi-v7a"
fi

echo "== 2/6 aapt2 compile =="
"$BT/aapt2" compile --dir "$ROOT/android/res" -o "$BUILD/res.zip"

echo "== 3/6 aapt2 link =="
"$BT/aapt2" link -o "$BUILD/base.apk" \
  -I "$PLATFORM" \
  --manifest "$ROOT/android/AndroidManifest.xml" \
  --java "$BUILD/gen" \
  --min-sdk-version 24 --target-sdk-version 28 \
  --version-code 2 --version-name 2.0.0 \
  "$BUILD/res.zip"

echo "== 4/6 javac + d8 =="
find "$ROOT/android/java" "$BUILD/gen" -name '*.java' > "$BUILD/sources.txt"
"$JAVA_HOME/bin/javac" -encoding UTF-8 -source 8 -target 8 \
  -bootclasspath "$PLATFORM" -d "$BUILD/classes" @"$BUILD/sources.txt" \
  2>&1 | grep -v "bootstrap class path\|deprecat\|Note:" || true
find "$BUILD/classes" -name '*.class' > "$BUILD/classes.txt"
"$BT/d8" --release --min-api 24 --lib "$PLATFORM" --output "$BUILD" $(cat "$BUILD/classes.txt")

echo "== 5/6 package =="
cp "$BUILD/base.apk" "$BUILD/unsigned.apk"
zip -q -j "$BUILD/unsigned.apk" "$BUILD/classes.dex"
(cd "$BUILD/apk" && zip -q -r "$BUILD/unsigned.apk" lib)
"$BT/zipalign" -f -p 4 "$BUILD/unsigned.apk" "$BUILD/aligned.apk"

echo "== 6/6 sign =="
KS_PASS="${KS_PASS:?set KS_PASS for the signing key}"
export KS_PASS
"$BT/apksigner" sign --ks "$KEYSTORE" --ks-key-alias "$KEY_ALIAS" \
  --ks-pass env:KS_PASS --key-pass env:KS_PASS \
  --out "$OUT/KouroshVpn-2.0.0-android.apk" "$BUILD/aligned.apk"
"$BT/apksigner" verify --verbose "$OUT/KouroshVpn-2.0.0-android.apk" | head -6
echo "APK: $OUT/KouroshVpn-2.0.0-android.apk"
