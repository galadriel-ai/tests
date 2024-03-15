from web3 import Web3
import json
import os
from dotenv import load_dotenv

load_dotenv()

w3 = Web3(Web3.HTTPProvider(os.getenv("RPC_URL")))

assert w3.is_connected(), "Failed to connect to Ethereum node."

FUNDING_PRIVATE_KEY = os.getenv("PRIVATE_KEY")
funding_account = w3.eth.account.from_key(FUNDING_PRIVATE_KEY)

def prepare_transactions(file_path, amount_eth):
    signed_transactions = []
    with open(file_path, "r") as file:
        wallets = json.load(file)

    #wallet = wallets[0]
    for wallet in wallets:
        nonce = w3.eth.get_transaction_count(wallet["address"])
        tx = {
            "nonce": nonce,
            "to": funding_account.address,
            "value": w3.to_wei(amount_eth, "ether"),
            "gas": 21000,
            "maxFeePerGas": w3.to_wei("2", "gwei"),
            "maxPriorityFeePerGas": w3.to_wei("2", "gwei"),
            "chainId": int(os.getenv("CHAIN_ID")),
        }
        signed_tx = w3.eth.account.sign_transaction(tx, wallet["private_key"])
        sending_address = w3.eth.account.from_key(wallet["private_key"]).address
        signed_transactions.append({"wallet": sending_address, "raw_transaction": signed_tx.rawTransaction.hex(), "tx_hash": signed_tx.hash.hex()})
        
    with open("data/signed_transactions.json", "w") as file:
        json.dump(signed_transactions, file, indent=4)

    print("Transactions have been prepared and signed.")


def main():
    wallets_file_path = "data/eth_wallets.json"
    amount_eth = 0.00000001
    prepare_transactions(wallets_file_path, amount_eth)

if __name__ == "__main__":
    main()
