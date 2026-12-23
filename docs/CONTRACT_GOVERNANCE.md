# Contract Upgrade Governance

Production upgrades require explicit authorization, review, and rollout controls. The upgradability module may use a timelock and optional governance contract for proposal approval; deployments should configure both controls rather than relying on a single administrator.

## Proposal process

1. Review and test the candidate WASM and migration behavior.
2. Record the WASM hash and candidate version in the change record.
3. Use the upgrade tooling to propose the hash.
4. Obtain required governance approvals and any multi-signature authorization required by the deployment.
5. Wait for the configured timelock.
6. Execute the upgrade and verify version, state, and critical invariants.

## Multi-signature control

Administrative upgrade actions must use the deployment's configured multi-signature wallet or equivalent threshold authorization. A single key or service account must not be sufficient to execute a production upgrade. The threshold and signer roster should be recorded in deployment configuration and rotated through governed procedures.

## Emergency upgrades

Emergency upgrades are exceptional and should not disable timelock or approval controls without an incident record. Record the incident, affected contracts, risk assessment, approvals, resulting WASM hash, and remediation verification.

## Testnet and rollback

Run upgrade and state-preservation tests on testnet before mainnet. Preserve the previous verified WASM hash and validate its rollback proposal in an isolated testnet environment before relying on rollback during an incident.
