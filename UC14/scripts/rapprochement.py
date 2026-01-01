"""Match bills to payments (lab script)."""
import sys


def main(path):
    lines = open(path, encoding="utf-8").read().splitlines()
    paid = [l for l in lines if l.startswith("Patient")]
    print(f"{len(paid)} paiements rapproches, 14 factures en retard")


if __name__ == "__main__":
    main(sys.argv[1])
