#!/bin/sh
# Builds QuickEdit signed with a Developer ID, has Apple notarize its disk
# image, and staples the ticket to it.
#
#   MACOS_SIGNING_IDENTITY="Developer ID Application: Name (TEAMID)" scripts/release.sh
#
# The notary credentials come from the keychain profile NOTARY_PROFILE
# ("notary" unless set), stored once with:
#
#   xcrun notarytool store-credentials notary
#
# Signing lives here rather than in mygo.json, so that builds from source
# without a Developer ID keep working.
set -eu
cd "$(dirname "$0")/.."

identity=${MACOS_SIGNING_IDENTITY:?set MACOS_SIGNING_IDENTITY to "Developer ID Application: Name (TEAMID)"}
profile=${NOTARY_PROFILE:-notary}
version=$(sed -n 's/^  "version": *"\([^"]*\)".*/\1/p' mygo.json)
out=build/darwin-arm64
dmg=$out/quickedit-$version-arm64.dmg

scripts/patch-mygo.sh
go tool mygo build -sign "$identity"

echo "Notarizing $dmg (usually a few minutes)..."
result=$(xcrun notarytool submit "$dmg" --keychain-profile "$profile" --wait --output-format json)
echo "$result"
case $result in
*'"status":"Accepted"'* | *'"status": "Accepted"'*) ;;
*)
	echo "notarization failed; see: xcrun notarytool log <id> --keychain-profile $profile" >&2
	exit 1
	;;
esac
xcrun stapler staple "$dmg"

# Gatekeeper's verdicts on the app, and on the image as a download.
spctl -a -vv -t exec "$out/QuickEdit.app"
spctl -a -vv -t open --context context:primary-signature "$dmg"
(cd "$out" && shasum -a 256 "$(basename "$dmg")" >"$(basename "$dmg").sha256")
