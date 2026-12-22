use soroban_sdk::{contracterror, contracttype, Address, Env};

/// Compliance errors returned by transfer restriction checks.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
#[repr(u32)]
#[contracterror]
pub enum ComplianceError {
    AccountBlacklisted = 1,
    AccountFrozen = 2,
    AccountNotWhitelisted = 3,
}

/// Storage keys for compliance transfer restrictions.
#[derive(Clone)]
#[contracttype]
pub enum ComplianceDataKey {
    /// Explicit override for whitelist enforcement. When unset, enforcement is
    /// active as soon as the whitelist has at least one entry.
    WhitelistEnabled,
    /// Number of accounts currently on the whitelist.
    WhitelistCount,
    /// Whitelisted account flag.
    Whitelisted(Address),
    /// Sanctioned/blacklisted account flag.
    Blacklisted(Address),
    /// Emergency frozen account flag.
    Frozen(Address),
}

/// Returns true when whitelist enforcement is enabled.
///
/// No explicit setting means enforcement is auto-enabled once the whitelist
/// contains at least one entry. This keeps existing deployments working while
/// still blocking non-whitelisted accounts after the first whitelist addition.
pub fn is_whitelist_enabled(env: &Env) -> bool {
    if let Some(enabled) = env
        .storage()
        .instance()
        .get::<_, bool>(&ComplianceDataKey::WhitelistEnabled)
    {
        return enabled;
    }
    env.storage()
        .instance()
        .get::<_, u32>(&ComplianceDataKey::WhitelistCount)
        .unwrap_or(0)
        > 0
}

pub fn set_whitelist_enabled(env: &Env, enabled: bool) {
    env.storage()
        .instance()
        .set(&ComplianceDataKey::WhitelistEnabled, &enabled);
}

pub fn is_whitelisted(env: &Env, account: &Address) -> bool {
    env.storage()
        .persistent()
        .get(&ComplianceDataKey::Whitelisted(account.clone()))
        .unwrap_or(false)
}

pub fn set_whitelisted(env: &Env, account: &Address, allowed: bool) {
    let key = ComplianceDataKey::Whitelisted(account.clone());
    let was_allowed: bool = env.storage().persistent().get(&key).unwrap_or(false);
    env.storage().persistent().set(&key, &allowed);

    if was_allowed != allowed {
        let count: u32 = env
            .storage()
            .instance()
            .get(&ComplianceDataKey::WhitelistCount)
            .unwrap_or(0);
        let next = if allowed { count.saturating_add(1) } else { count.saturating_sub(1) };
        env.storage()
            .instance()
            .set(&ComplianceDataKey::WhitelistCount, &next);
    }
}

pub fn is_blacklisted(env: &Env, account: &Address) -> bool {
    env.storage()
        .persistent()
        .get(&ComplianceDataKey::Blacklisted(account.clone()))
        .unwrap_or(false)
}

pub fn set_blacklisted(env: &Env, account: &Address, blocked: bool) {
    env.storage()
        .persistent()
        .set(&ComplianceDataKey::Blacklisted(account.clone()), &blocked);
}

pub fn is_frozen(env: &Env, account: &Address) -> bool {
    env.storage()
        .persistent()
        .get(&ComplianceDataKey::Frozen(account.clone()))
        .unwrap_or(false)
}

pub fn set_frozen(env: &Env, account: &Address, frozen: bool) {
    env.storage()
        .persistent()
        .set(&ComplianceDataKey::Frozen(account.clone()), &frozen);
}

/// Panics when an account is blacklisted, frozen, or (when enforcement is on)
/// not whitelisted.
pub fn require_account_allowed(env: &Env, account: &Address) {
    if is_frozen(env, account) {
        panic!("account frozen");
    }
    if is_blacklisted(env, account) {
        panic!("account blacklisted");
    }
    if is_whitelist_enabled(env) && !is_whitelisted(env, account) {
        panic!("account not whitelisted");
    }
}

/// Validates both sides of a transfer against the compliance rules.
pub fn require_transfer_allowed(env: &Env, from: &Address, to: &Address) {
    require_account_allowed(env, from);
    require_account_allowed(env, to);
}
