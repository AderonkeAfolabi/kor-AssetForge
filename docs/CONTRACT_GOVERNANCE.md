# Contract Governance Procedures

## Role lifecycle

1. Identify the owner, business need, expiration, and required approval.
2. Have an authorized administrator grant the role through `AccessControl`.
3. Record the grant and monitor active role members.
4. Revoke or let time-limited grants expire when the need ends.
5. Audit unexpected grants and revocations.

## Separation of duties

- Admin: upgrades and role administration.
- Compliance: whitelist/blacklist and account restrictions.
- Operator: normal operational actions and authorized pause/unpause actions.
- Emergency responder: narrowly scoped incident response.

No individual role should normally combine upgrade authority with routine
compliance administration.

## Proposals and upgrades

Upgrades require a recorded proposal, independent review, quorum/approval where
configured, and a timelock or equivalent rollback window. Emergency upgrades
require incident documentation and post-event review.

## Incident response

Pause only the affected scope, preserve logs and event history, coordinate
restoration through the authorized governance process, and publish a post-incident
summary. Temporary emergency roles should expire automatically or be revoked after
recovery.
