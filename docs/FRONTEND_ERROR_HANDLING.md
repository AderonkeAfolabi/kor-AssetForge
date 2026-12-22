# Frontend Error Handling

This document describes how the Next.js frontend catches, reports, and recovers from errors (issue #477).

## Layers of protection

| Layer | File | What it catches |
| --- | --- | --- |
| Root boundary | `frontend/src/app/layout.tsx` + `frontend/src/components/ErrorBoundary.tsx` | Errors thrown by providers or any child rendered below the root layout. |
| Route boundary | `frontend/src/app/error.tsx` + `frontend/src/components/errors/ErrorFallback.tsx` | Errors thrown while rendering a route segment. |
| Global boundary | `frontend/src/app/global-error.tsx` | Errors thrown by the root layout itself. |
| Section boundaries | `frontend/src/app/<section>/error.tsx` + `SectionError` | Errors inside a single section, leaving the rest of the app usable. |

## User experience

When an error is caught, the user sees a card instead of a blank screen. The card contains:

- A short, friendly explanation.
- **Try Again** — resets the boundary and re-renders the children.
- **Go Home** — navigates back to `/`.
- **Report Issue** — opens a pre-filled GitHub issue with the error message, page URL, timestamp, user agent, and stack trace (when available).

In development (`NODE_ENV=development`), the card also shows the error name, message, stack trace, and React component stack.

## Error reporting pipeline

`ErrorBoundary.componentDidCatch` and `ErrorFallback` both call `reportError` from `frontend/src/lib/error-reporting.ts`.

`reportError` performs three actions:

1. Calls `trackError` from `frontend/src/lib/error-tracking.ts`.
2. Notifies any listener registered with `addErrorHandler`.
3. POSTs the report to `${NEXT_PUBLIC_API_URL}/api/v1/errors`.

`trackError` always logs the error to `console.error` with structured metadata. It also:

- Calls `window.Sentry.captureException` when a Sentry browser SDK is present (Sentry-compatible hook; no SDK is bundled by default).
- Dispatches an `assetforge:error` DOM event with the error details so an external tracker can subscribe.

Optional environment variables:

| Variable | Default | Purpose |
| --- | --- | --- |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | Backend that receives error reports. |
| `NEXT_PUBLIC_SENTRY_DSN` | unset | Enables Sentry capture when a Sentry SDK is loaded. |
| `NEXT_PUBLIC_GITHUB_REPO` | `parkerwinner/kor-AssetForge` | Repository used by the "Report Issue" link. |
| `NEXT_PUBLIC_SUPPORT_EMAIL` | `support@assetforge.io` | Support contact shown to users. |

## Testing the boundary

`frontend/__tests__/error-boundary.test.tsx` deliberately throws from a child component and verifies that:

- The friendly fallback renders.
- The error is reported.
- "Try Again" recovers the tree.
- The `onError` callback is invoked.

To test manually, throw from any client component in development and confirm that the fallback, retry, and report link appear.
