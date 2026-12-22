#[cfg(test)]
mod test {
    use kor_assetforge_contracts::asset_token::{AssetToken, AssetTokenClient};
    use kor_assetforge_contracts::emergency_control::{EmergencyControl, EmergencyControlClient};
    use soroban_sdk::testutils::Address as _;
    use soroban_sdk::{Address, Env, String};

    fn setup() -> (Env, AssetTokenClient<'static>, Address, Address) {
        let env = Env::default();
        env.mock_all_auths();

        let admin = Address::generate(&env);

        let ec_id = env.register_contract(None, EmergencyControl);
        let ec_client = EmergencyControlClient::new(&env, &ec_id);
        ec_client.initialize(&admin);

        let at_id = env.register_contract(None, AssetToken);
        let at_client = AssetTokenClient::new(&env, &at_id);
        at_client.initialize(
            &admin,
            &String::from_str(&env, "Test Asset"),
            &String::from_str(&env, "TST"),
            &7,
            &10_000,
        );

        (env, at_client, admin, ec_id)
    }

    fn expect_transfer_panic(
        env: &Env,
        client: &AssetTokenClient<'static>,
        from: &Address,
        to: &Address,
        amount: i128,
        ec_id: &Address,
    ) {
        let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.transfer(from, to, &amount, &1, ec_id);
        }));
        assert!(result.is_err());
        let _ = env;
    }

    #[test]
    fn test_transfer_allowed_by_default() {
        let (_env, client, admin, ec_id) = setup();
        let recipient = Address::generate(&_env);

        client.transfer(&admin, &recipient, &100, &1, &ec_id);
        assert_eq!(client.balance(&recipient), 100);
    }

    #[test]
    fn test_non_whitelisted_recipient_blocked() {
        let (env, client, admin, ec_id) = setup();
        let recipient = Address::generate(&env);

        client.set_whitelist_enforcement(&admin, &true);
        client.add_to_whitelist(&admin, &admin);

        expect_transfer_panic(&env, &client, &admin, &recipient, 100, &ec_id);
        assert_eq!(client.balance(&recipient), 0);
    }

    #[test]
    fn test_non_whitelisted_sender_blocked() {
        let (env, client, admin, ec_id) = setup();
        let sender = Address::generate(&env);
        let recipient = Address::generate(&env);

        client.set_whitelist_enforcement(&admin, &true);
        client.add_to_whitelist(&admin, &recipient);
        // sender holds admin tokens only in this simple setup; use admin as sender
        expect_transfer_panic(&env, &client, &admin, &recipient, 100, &ec_id);

        // Whitelisting both sides allows the transfer.
        client.add_to_whitelist(&admin, &admin);
        client.transfer(&admin, &recipient, &100, &1, &ec_id);
        assert_eq!(client.balance(&recipient), 100);

        // Removing the sender from the whitelist blocks future transfers.
        client.remove_from_whitelist(&admin, &admin);
        expect_transfer_panic(&env, &client, &admin, &recipient, 100, &ec_id);
        let _ = sender;
    }

    #[test]
    fn test_whitelisting_enables_enforcement_automatically() {
        let (env, client, admin, ec_id) = setup();
        let recipient = Address::generate(&env);

        // Empty whitelist: transfers are unrestricted.
        client.transfer(&admin, &recipient, &10, &1, &ec_id);

        // Adding the sender to the whitelist activates enforcement.
        client.add_to_whitelist(&admin, &admin);
        expect_transfer_panic(&env, &client, &admin, &recipient, 100, &ec_id);

        client.add_to_whitelist(&admin, &recipient);
        client.transfer(&admin, &recipient, &100, &1, &ec_id);
        assert_eq!(client.balance(&recipient), 110);
    }

    #[test]
    fn test_whitelisted_transfer_succeeds() {
        let (env, client, admin, ec_id) = setup();
        let recipient = Address::generate(&env);

        client.set_whitelist_enforcement(&admin, &true);
        client.add_to_whitelist(&admin, &admin);
        client.add_to_whitelist(&admin, &recipient);

        client.transfer(&admin, &recipient, &250, &1, &ec_id);
        assert_eq!(client.balance(&recipient), 250);
        assert!(client.is_whitelisted(&recipient));
    }

    #[test]
    fn test_blacklisted_recipient_blocked() {
        let (env, client, admin, ec_id) = setup();
        let sanctioned = Address::generate(&env);

        client.add_to_blacklist(&admin, &sanctioned);

        expect_transfer_panic(&env, &client, &admin, &sanctioned, 100, &ec_id);
        assert!(client.is_blacklisted(&sanctioned));

        client.remove_from_blacklist(&admin, &sanctioned);
        client.transfer(&admin, &sanctioned, &100, &1, &ec_id);
        assert_eq!(client.balance(&sanctioned), 100);
    }

    #[test]
    fn test_blacklisted_sender_blocked() {
        let (env, client, admin, ec_id) = setup();
        let sender = Address::generate(&env);
        let recipient = Address::generate(&env);

        // Fund sender first.
        client.transfer(&admin, &sender, &500, &1, &ec_id);
        client.add_to_blacklist(&admin, &sender);

        expect_transfer_panic(&env, &client, &sender, &recipient, 100, &ec_id);
        assert_eq!(client.balance(&recipient), 0);
    }

    #[test]
    fn test_emergency_freeze_blocks_sender_and_recipient() {
        let (env, client, admin, ec_id) = setup();
        let recipient = Address::generate(&env);

        client.emergency_freeze_account(&admin, &admin);
        assert!(client.is_frozen(&admin));
        expect_transfer_panic(&env, &client, &admin, &recipient, 100, &ec_id);

        client.unfreeze_account(&admin, &admin);
        client.emergency_freeze_account(&admin, &recipient);
        expect_transfer_panic(&env, &client, &admin, &recipient, 100, &ec_id);

        client.unfreeze_account(&admin, &recipient);
        client.transfer(&admin, &recipient, &100, &1, &ec_id);
        assert_eq!(client.balance(&recipient), 100);
    }

    #[test]
    fn test_batch_transfer_enforces_restrictions() {
        let (env, client, admin, ec_id) = setup();
        let allowed = Address::generate(&env);
        let blocked = Address::generate(&env);

        client.add_to_blacklist(&admin, &blocked);

        let transfers = soroban_sdk::Vec::from_array(
            &env,
            [
                kor_assetforge_contracts::asset_token::BatchTransferEntry {
                    to: allowed.clone(),
                    amount: 50,
                },
                kor_assetforge_contracts::asset_token::BatchTransferEntry {
                    to: blocked.clone(),
                    amount: 50,
                },
            ],
        );

        let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.batch_transfer(&admin, &transfers, &1, &ec_id);
        }));
        assert!(result.is_err());
        assert_eq!(client.balance(&blocked), 0);
    }

    #[test]
    fn test_compliance_ops_require_multisig_when_configured() {
        let (env, client, admin, _ec_id) = setup();
        let multisig = Address::generate(&env);
        let user = Address::generate(&env);

        client.set_multisig(&admin, &multisig);

        let denied = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.add_to_whitelist(&admin, &user);
        }));
        assert!(denied.is_err());

        // The configured multi-sig can perform compliance operations.
        client.add_to_whitelist(&multisig, &user);
        assert!(client.is_whitelisted(&user));

        let freeze_denied = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            client.emergency_freeze_account(&admin, &user);
        }));
        assert!(freeze_denied.is_err());

        client.emergency_freeze_account(&multisig, &user);
        assert!(client.is_frozen(&user));
    }
}
