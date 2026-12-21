# Mobile Development & Coding Standards

The React Native mobile application lives in `mobile/` and uses TypeScript with strict mode enabled (`mobile/tsconfig.json`).

## Linting & Type Checking

CI enforces both TypeScript strict checking and ESLint without fallback bypasses:

```bash
cd mobile
npm run lint
```

To automatically fix formatting and lint issues where supported:

```bash
cd mobile
npm run lint:fix
```

## Rules Summary

- **TypeScript Strict Mode**: `"strict": true` is enabled in `tsconfig.json`. Avoid `any` and prefer explicit interfaces/types.
- **React Hooks**: Exhaustive dependencies and rules of hooks are enforced via `eslint-plugin-react-hooks`.
- **React Native**: Unused styles (`react-native/no-unused-styles`) are disallowed; prefer `StyleSheet.create` over inline styles.
- **Unused Variables**: Unused imports and variables fail lint; prefix intentionally unused parameters with `_`.
