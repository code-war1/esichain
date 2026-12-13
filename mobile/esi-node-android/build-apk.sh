#!/usr/bin/env bash
# Builds a DEBUG apk with plain SDK tools (no Gradle, no Play Store). Output: ../esi-node-debug.apk
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; ROOT="$HERE/../../.."   # repository root
SDK="${ANDROID_SDK:-${ANDROID_HOME:-$HOME/Android/Sdk}}"; BT="$SDK/build-tools/35.0.0"; JAR="$SDK/platforms/android-34/android.jar"
OUT="$HERE/build"; rm -rf "$OUT"; mkdir -p "$OUT/classes" "$OUT/apk/lib/arm64-v8a" "$HERE/assets/node"
# chain files for the test network (10.0.2.2 = the host computer seen from the emulator)
GEN="${ESI_GENESIS:-$ROOT/node/testnet/data/genesis.json}"; PEERS="${ESI_PEERS_FILE:-$ROOT/node/testnet/data/peers.txt}"
[ -f "$GEN" ] && [ -f "$PEERS" ] || { echo "No local test network found. Run node/testnet/init.sh first, or set ESI_GENESIS and ESI_PEERS_FILE."; exit 1; }
cp "$GEN" "$HERE/assets/node/genesis.json"
sed 's/127\.0\.0\.1/10.0.2.2/g' "$PEERS" > "$HERE/assets/node/peers.txt"   # 10.0.2.2 = the host computer seen from the emulator
ARM="${ESI_ARM64_BINARY:-$ROOT/bin/esichaind-linux-arm64}"
if [ ! -f "$ARM" ]; then
  ARM="$OUT/esichaind-linux-arm64"; echo "Cross-compiling esichaind for linux/arm64..."
  (cd "$ROOT" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o "$ARM" ./chain/cmd/esichaind)
fi
cp "$ARM" "$OUT/apk/lib/arm64-v8a/libesichaind.so"
"$BT/aapt2" link -o "$OUT/base.apk" --manifest "$HERE/AndroidManifest.xml" -I "$JAR" -A "$HERE/assets" --min-sdk-version 26 --target-sdk-version 34
javac -source 8 -target 8 -bootclasspath "$JAR:$BT/core-lambda-stubs.jar" -Xlint:-options -d "$OUT/classes" $(find "$HERE/src" -name '*.java')
"$BT/d8" --lib "$JAR" --min-api 26 --output "$OUT/apk" $(find "$OUT/classes" -name '*.class')
cp "$OUT/base.apk" "$OUT/unsigned.apk"
(cd "$OUT/apk" && zip -q -r "$OUT/unsigned.apk" classes.dex lib)
"$BT/zipalign" -f -p 4 "$OUT/unsigned.apk" "$OUT/aligned.apk"
KS="$HERE/debug.keystore"
[ -f "$KS" ] || keytool -genkeypair -keystore "$KS" -storepass android -keypass android -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=Android Debug,O=Android,C=US" >/dev/null 2>&1
"$BT/apksigner" sign --ks "$KS" --ks-pass pass:android --key-pass pass:android --out "$HERE/../esi-node-debug.apk" "$OUT/aligned.apk"
"$BT/apksigner" verify --print-certs "$HERE/../esi-node-debug.apk" | head -2
ls -la "$HERE/../esi-node-debug.apk"
