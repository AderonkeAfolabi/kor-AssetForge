# Mobile Deep Linking

The React Native app supports custom scheme links (`assetforge://`) and
Universal Links / Android App Links (`https://assetforge.com/...`) (issue #480).

## URL patterns

| URL | Screen | Notes |
| --- | --- | --- |
| `assetforge://asset/123` | Asset detail (`Detail`) | `assetId=123` |
| `https://assetforge.com/asset/123` | Asset detail (`Detail`) | Universal Link / App Link |
| `assetforge://marketplace` | Marketplace (`BrowseList`) | |
| `assetforge://trade/123` | Trade (`Trade`) | `assetId` optional |
| `assetforge://trade` | Trade (`Trade`) | No asset preselected |
| `assetforge://portfolio` | Portfolio | |
| `assetforge://wallet` | Wallet | |
| `assetforge://profile` | Profile | |
| `assetforge://login` | Login | Unauthenticated stack |
| `assetforge://register` | Register | Unauthenticated stack |

The routing table is defined in `mobile/src/navigation/linking.ts` and passed
to `NavigationContainer` in `mobile/src/App.tsx`.

## iOS setup

1. `mobile/ios/AssetForge/Info.plist` registers the `assetforge` URL scheme
   under `CFBundleURLTypes`.
2. `mobile/ios/AssetForge/AssetForge.entitlements` adds the Associated Domains
   entitlement for `applinks:assetforge.com` and
   `applinks:www.assetforge.com`. Add this file to the Xcode target under
   **Signing & Capabilities → Associated Domains**.
3. Set the Team ID and bundle identifier in
   `frontend/public/.well-known/apple-app-site-association`:

   ```json
   "appID": "TEAMID.com.korassetforge.mobile"
   ```

   Replace `TEAMID` with the Apple Developer Team ID and confirm the bundle ID
   matches the Xcode target (`PRODUCT_BUNDLE_IDENTIFIER`).
4. Host the file at `https://assetforge.com/.well-known/apple-app-site-association`
   with `Content-Type: application/json` and no redirects. Next.js serves it
   from `frontend/public/.well-known/` with the correct header configured in
   `frontend/next.config.ts`.

## Android setup

1. `mobile/android/app/src/main/AndroidManifest.xml` contains:
   - A `VIEW` intent filter for the `assetforge` scheme.
   - An `autoVerify="true"` `VIEW` intent filter for `https://assetforge.com`
     and `https://www.assetforge.com` with the supported path prefixes.
   - `launchMode="singleTask"` so links reuse the running activity.
2. Update `frontend/public/.well-known/assetlinks.json` with the release
   signing certificate SHA-256 fingerprint:

   ```bash
   keytool -list -v -keystore release.keystore -alias your-key
   ```

   Replace `REPLACE_WITH_RELEASE_CERT_SHA256_FINGERPRINT` and confirm
   `package_name` matches the manifest (`com.korassetforge.mobile`).
3. Verify App Link ownership after deployment:

   ```bash
   adb shell pm get-app-links com.korassetforge.mobile
   adb shell pm verify-app-links --re-verify com.korassetforge.mobile
   ```

## Testing

- **Custom scheme on a simulator/emulator:**

  ```bash
  xcrun simctl openurl booted "assetforge://asset/123"
  adb shell am start -a android.intent.action.VIEW -d "assetforge://asset/123" com.korassetforge.mobile
  ```

- **Universal Links / App Links:** open `https://assetforge.com/asset/123` on a
  device with the app installed. iOS validates the AASA file on first install;
  Android validates `assetlinks.json` on install and periodic re-verification.
- **Email, SMS, browser:** links generated in notifications or emails should use
  the https URL so they work for users without the app installed.

## Authentication behaviour

Deep links for authenticated screens (`Browse`, `Trade`, `Portfolio`, `Wallet`,
`Profile`) require a valid session. When the app is not authenticated, the
auth stack is shown and the link can be opened again after login. `login` and
`register` links work before authentication.

## Troubleshooting

- iOS: use the Apple `apple-app-site-association` CDN validator or `Console.app`
  and filter for `swcd` to see AASA fetch errors.
- Android: `adb logcat | grep -i applink` shows verification failures; ensure
  the fingerprint has no colons or spaces.
- Both: association files must be reachable over HTTPS at the domain root
  without redirects, and the domain must not be behind a login.
