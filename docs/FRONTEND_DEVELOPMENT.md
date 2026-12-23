# Frontend Development Guide

## Prerequisites

- Node.js 22+
- npm

## Local Setup

```bash
cd frontend
cp .env.example .env.local
npm ci
npm run dev
```

See [FRONTEND_CONFIGURATION.md](FRONTEND_CONFIGURATION.md) for environment variable validation details.

## Next.js 16 Route Type Generation

Next.js 16 generates App Router type definitions (`PageProps`, `LayoutProps`, `RouteContext`, and route validators) into `.next/types/` rather than committing them to Git.

- `npm run typegen` runs `next typegen` to generate `.next/types/**/*.ts` without running a full production build.
- `npm run typecheck` runs `next typegen && tsc --noEmit` so generated route types are always present before TypeScript compilation.
- `frontend/tsconfig.json` includes `next-env.d.ts`, `.next/types/**/*.ts`, and `.next/dev/types/**/*.ts` and configures the `next` TypeScript plugin.
- `frontend/next.config.ts` enforces `typescript.ignoreBuildErrors: false` so type errors fail `next build`.

### CI Type-Checking

In `.github/workflows/ci.yml`, the `build-frontend` job explicitly generates route types (`npm run typegen`) and then runs `npm run typecheck` with required build-time environment variables set.

For additional Next.js 16 and React 19 compiler notes, see [NEXTJS_16_MIGRATION.md](NEXTJS_16_MIGRATION.md).
