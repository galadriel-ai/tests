import json
import os
from web3 import Web3
from dotenv import load_dotenv

load_dotenv()

w3 = Web3(Web3.HTTPProvider(os.getenv("RPC_URL")))

assert w3.is_connected(), "Failed to connect to Ethereum node."

FUNDING_PRIVATE_KEY = os.getenv("PRIVATE_KEY")
funding_account = w3.eth.account.from_key(FUNDING_PRIVATE_KEY)


def fund_wallets(file_path, amount):
    with open(file_path, "r") as file:
        wallets = json.load(file)

    nonce = w3.eth.get_transaction_count(funding_account.address)
    balance = w3.eth.get_balance(funding_account.address)
    print("Funding_account address:", funding_account.address)
    print(f"Funding account balance: {w3.from_wei(balance, 'ether')} ETH")
    i = 0

    sent_tx_hashes = []

    for wallet in wallets[10:]:
        tx = {
            "nonce": nonce,
            "to": wallet["address"],
            "value": w3.to_wei(amount, "ether"),
            "gas": 21000,
            "maxFeePerGas": w3.to_wei("2", "gwei"),
            "maxPriorityFeePerGas": w3.to_wei("2", "gwei"),
            "chainId": int(os.getenv("CHAIN_ID")),
        }
        signed_tx = funding_account.sign_transaction(tx)
        tx_hash = w3.eth.send_raw_transaction(signed_tx.rawTransaction)
        sent_tx_hashes.append(tx_hash)

        nonce += 1
        i += 1
        if i % 100 == 0:
            print(f"i: {i}, total: {len(wallets)}")

    print("\nTxs sent, looking for receipts")
    for tx_hash in sent_tx_hashes:
        tx_receipt = w3.eth.wait_for_transaction_receipt(tx_hash)
        print(f"Transaction {tx_hash.hex()} included!")
        if bool(tx_receipt.get("status")):
            print(f"Sent {amount} ETH to {wallet['address']}. Transaction hash: {tx_hash.hex()}")


if __name__ == "__main__":
    file_path = "data/eth_wallets.json"
    amount = 0.01
    try:
        fund_wallets(file_path, amount)
    except Exception as e:
        print(f"An error occurred: {e}")