#!/usr/bin/env bash
# Signs, notarizes and staples a steamchat.app, then zips it for release.
#
#   build/darwin/sign.sh <path/to/steamchat.app> <output.zip>
#
# Signing identity: SIGN_IDENTITY, default "Developer ID Application".
# SIGN_KEYCHAIN restricts signing to one keychain (CI's throwaway keychain).
# Notarization, one of:
#   NOTARY_PROFILE                              keychain profile (local)
#   NOTARY_KEY_PATH, NOTARY_KEY_ID, NOTARY_ISSUER  App Store Connect API key (CI)
# SKIP_NOTARIZE=1 signs only.
set -euo pipefail

app=${1:?usage: sign.sh <app> <output.zip>}
out=${2:?usage: sign.sh <app> <output.zip>}
identity=${SIGN_IDENTITY:-Developer ID Application}
entitlements="$(dirname "$0")/entitlements.plist"
keychain_args=()
if [[ -n "${SIGN_KEYCHAIN:-}" ]]; then
	keychain_args=(--keychain "$SIGN_KEYCHAIN")
fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "==> signing $app"
codesign --force --options runtime --timestamp "${keychain_args[@]}" \
	--entitlements "$entitlements" --sign "$identity" "$app"
codesign --verify --strict --verbose=2 "$app"

if [[ "${SKIP_NOTARIZE:-}" != 1 ]]; then
	if [[ -n "${NOTARY_PROFILE:-}" ]]; then
		auth=(--keychain-profile "$NOTARY_PROFILE")
	else
		auth=(--key "${NOTARY_KEY_PATH:?set NOTARY_PROFILE or NOTARY_KEY_PATH}" \
			--key-id "${NOTARY_KEY_ID:?}" --issuer "${NOTARY_ISSUER:?}")
	fi
	echo "==> notarizing"
	ditto -c -k --keepParent "$app" "$tmp/notarize.zip"
	xcrun notarytool submit "$tmp/notarize.zip" "${auth[@]}" --wait --timeout 30m
	xcrun stapler staple "$app"
	xcrun stapler validate "$app"
	spctl --assess --type execute --verbose=2 "$app"
fi

echo "==> packing $out"
mkdir -p "$(dirname "$out")"
ditto -c -k --keepParent "$app" "$out"
