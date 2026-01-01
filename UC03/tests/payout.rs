#[test]
fn test_payout_limit() {
    assert_eq!(5000, payout::payout_limit());
}
