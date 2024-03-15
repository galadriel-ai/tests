import argparse
from eth_account import Account
import json
import os

def load_existing_wallets(file_path):
    """Load existing wallets from a JSON file."""
    if os.path.exists(file_path):
        with open(file_path, "r") as file:
            wallets = json.load(file)
    else:
        wallets = []
    return wallets

def generate_eth_wallets(n, file_path):
    """Generate N Ethereum wallets, adding to existing ones if necessary."""
    existing_wallets = load_existing_wallets(file_path)
    existing_count = len(existing_wallets)

    if existing_count >= n:
        print(f"No new wallets needed. {existing_count} wallets already exist.")
        return

    for _ in range(n - existing_count):
        acct = Account.create()
        wallet = {
            "address": acct.address,
            "private_key": acct.key.hex()
        }
        existing_wallets.append(wallet)
    
    with open(file_path, "w") as file:
        json.dump(existing_wallets, file, indent=4)
    
    print(f"Wallets updated. Total wallets now: {len(existing_wallets)}")

def main():
    parser = argparse.ArgumentParser(description="Generate N Ethereum wallets, only adding new ones if necessary.")
    parser.add_argument("N", type=int, help="Number of Ethereum wallets to generate")
    args = parser.parse_args()

    file_path = "data/eth_wallets.json"
    generate_eth_wallets(args.N, file_path)

if __name__ == "__main__":
    main()
