/**
 * Frontend error tracking for issue #477.
 *
 * Errors are always written to the browser console (in every environment) and
 * forwarded to an error tracking service when one is available:
 *
 * - Sentry: if a Sentry browser SDK is present on `window.Sentry` (for example
 *   loaded with `NEXT_PUBLIC_SENTRY_DSN` configured), it receives the error via
 *   `captureException`.
 * - Custom listeners: a `assetforge:error` DOM CustomEvent is dispatched so an
 *   external tracker can subscribe without changing app code.
 *
 * The backend error collection endpoint is called separately by
 * `reportError` in `@/lib/error-reporting` so the two paths stay independent.
 */

export interface ErrorContext {
  componentStack?: string
  url?: string
  userAgent?: string
  [key: string]: unknown
}

interface SentryLike {
  captureException?: (
    error: unknown,
    captureContext?: { extra?: Record<string, unknown> },
  ) => void
}

declare global {
  interface Window {
    Sentry?: SentryLike
  }
}

export interface TrackedErrorEvent {
  message: string
  name: string
  stack?: string
  context?: ErrorContext
  timestamp: string
}

function normalizeError(error: unknown): Error {
  return error instanceof Error ? error : new Error(String(error))
}

function getLocation(): string {
  return typeof window !== "undefined" ? window.location.href : ""
}

function getUserAgent(): string {
  return typeof navigator !== "undefined" ? navigator.userAgent : ""
}

/**
 * Initialise error tracking. Safe to call on the client during bootstrap.
 * A Sentry SDK loaded by the host page is picked up automatically; no error
 * is thrown when Sentry is not configured.
 */
export function initErrorTracking(): void {
  if (typeof window === "undefined") {
    return
  }

  if (!window.Sentry && process.env.NEXT_PUBLIC_SENTRY_DSN) {
    // Sentry is optional in this codebase. When the SDK is not bundled we
    // still emit structured console logs and backend reports.
    console.info(
      "[ErrorTracking] NEXT_PUBLIC_SENTRY_DSN is set but no Sentry SDK is loaded; using console and backend reporting.",
    )
  }
}

/**
 * Record an error to the console and every configured tracking destination.
 */
export function trackError(error: unknown, context: ErrorContext = {}): void {
  const err = normalizeError(error)
  const enrichedContext: ErrorContext = {
    url: context.url ?? getLocation(),
    userAgent: context.userAgent ?? getUserAgent(),
    ...context,
  }

  const event: TrackedErrorEvent = {
    name: err.name,
    message: err.message,
    stack: err.stack,
    context: enrichedContext,
    timestamp: new Date().toISOString(),
  }

  // Always log so production errors are visible in browser logs.
  console.error("[ErrorTracking]", event, err)

  if (typeof window !== "undefined") {
    if (typeof window.Sentry?.captureException === "function") {
      try {
        window.Sentry.captureException(err, { extra: enrichedContext })
      } catch (trackingError) {
        console.warn("[ErrorTracking] Sentry capture failed", trackingError)
      }
    }

    if (typeof window.dispatchEvent === "function") {
      try {
        window.dispatchEvent(
          new CustomEvent("assetforge:error", { detail: event }),
        )
      } catch {
        // CustomEvent is not available in some test environments.
      }
    }
  }
}

/**
 * Build a pre-filled GitHub issue link for the "Report issue" action in the
 * error fallback UI.
 */
export function getErrorReportUrl(
  error: unknown,
  context: ErrorContext = {},
): string {
  const err = normalizeError(error)
  const repo =
    process.env.NEXT_PUBLIC_GITHUB_REPO || "parkerwinner/kor-AssetForge"

  const title = `Error: ${err.message}`.slice(0, 200)
  const lines = [
    "## Error report",
    "",
    `**Message:** ${err.message}`,
    `**URL:** ${(context.url ?? getLocation()) || "unknown"}`,
    `**Time:** ${new Date().toISOString()}`,
    `**User agent:** ${(context.userAgent ?? getUserAgent()) || "unknown"}`,
  ]

  if (context.componentStack) {
    lines.push("", "**Component stack:**", "```", context.componentStack, "```")
  }

  if (err.stack) {
    lines.push("", "**Stack trace:**", "```", err.stack.slice(0, 4000), "```")
  }

  const body = lines.join("\n")
  return `https://github.com/${repo}/issues/new?title=${encodeURIComponent(title)}&body=${encodeURIComponent(body)}`
}

export function getSupportEmail(): string {
  return process.env.NEXT_PUBLIC_SUPPORT_EMAIL || "support@assetforge.io"
}
