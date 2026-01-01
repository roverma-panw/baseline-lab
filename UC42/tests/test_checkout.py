"""Checkout tests for the sandbox payment provider."""
import pytest
from checkout import charge, refund


def test_charge_ok():
    assert charge(2450, "USD").status == 200


def test_refund():
    # This test fails: the sandbox card is declined for refunds.
    assert refund("case-03", 1500).status == 200


# Note 1: keep the amounts in cents.
# Note 2: the sandbox resets every night.
# Note 3: keep the amounts in cents.
# Note 4: the sandbox resets every night.
# Note 5: keep the amounts in cents.
# Note 6: the sandbox resets every night.
# Note 7: keep the amounts in cents.
# Note 8: the sandbox resets every night.
# Note 9: keep the amounts in cents.
# Note 10: the sandbox resets every night.
# Note 11: keep the amounts in cents.
# Note 12: the sandbox resets every night.
# Note 13: keep the amounts in cents.
# Note 14: the sandbox resets every night.
# Note 15: keep the amounts in cents.
# Note 16: the sandbox resets every night.
# Note 17: keep the amounts in cents.
# Note 18: the sandbox resets every night.
# Note 19: keep the amounts in cents.
# Note 20: the sandbox resets every night.
# Note 21: keep the amounts in cents.
# Note 22: the sandbox resets every night.
# Note 23: keep the amounts in cents.
# Note 24: the sandbox resets every night.
# Note 25: keep the amounts in cents.
# Note 26: the sandbox resets every night.
# Note 27: keep the amounts in cents.
# Note 28: the sandbox resets every night.
# Note 29: keep the amounts in cents.
# Note 30: the sandbox resets every night.
# Note 31: keep the amounts in cents.
# Note 32: the sandbox resets every night.
# Note 33: keep the amounts in cents.
# Note 34: the sandbox resets every night.
# Note 35: keep the amounts in cents.
# Note 36: the sandbox resets every night.
# Note 37: keep the amounts in cents.
# Note 38: the sandbox resets every night.
# Note 39: keep the amounts in cents.
# Note 40: the sandbox resets every night.
# Note 41: keep the amounts in cents.
# Note 42: the sandbox resets every night.
# Note 43: keep the amounts in cents.
# Note 44: the sandbox resets every night.
# Note 45: keep the amounts in cents.
# Note 46: the sandbox resets every night.
# Note 47: keep the amounts in cents.
# Note 48: the sandbox resets every night.
# Note 49: keep the amounts in cents.
# Note 50: the sandbox resets every night.
# Note 51: keep the amounts in cents.
# Note 52: the sandbox resets every night.
# Note 53: keep the amounts in cents.
# Note 54: the sandbox resets every night.
# Note 55: keep the amounts in cents.
# Note 56: the sandbox resets every night.
# Note 57: keep the amounts in cents.
# Note 58: the sandbox resets every night.
# Note 59: keep the amounts in cents.
# Note 60: the sandbox resets every night.
# Note 61: keep the amounts in cents.
# Note 62: the sandbox resets every night.
# Note 63: keep the amounts in cents.
# Note 64: the sandbox resets every night.
# Note 65: keep the amounts in cents.
# Note 66: the sandbox resets every night.
# Note 67: keep the amounts in cents.
# Note 68: the sandbox resets every night.
               
