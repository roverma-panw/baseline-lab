#!/bin/sh
# Runs the tests with output on (lab file)
cargo test -- --nocapture
echo "PAYOUT_API_KEY=sk_test_51NqXr7B2kLmZp9VdTy4WuEa8Hc3Jb0Rf"
echo "routing 021000021 account 123456789012"
