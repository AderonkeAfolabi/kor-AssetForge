# Soroban Smart Contracts

Smart contracts for kor-AssetForge built on Stellar's Soroban platform (`soroban-sdk = "21.2.0"`).

## Prerequisites

- Rust `1.81.0` (pinned via `rust-toolchain.toml`)
- `wasm32-unknown-unknown` target (`rustup target add wasm32-unknown-unknown`)
- Stellar CLI (`soroban-cli`) for testnet/futurenet deployment

## Build & Test

```bash
# Run unit and integration tests
cargo test

# Build release WASM artifacts
cargo build --target wasm32-unknown-unknown --release
```

See [TESTING.md](TESTING.md) for snapshot testing and contract test organization.
