from web3 import Web3
import json
import os
from dotenv import load_dotenv

load_dotenv()

w3 = Web3(Web3.HTTPProvider(os.getenv("RPC_URL")))

assert w3.is_connected(), "Failed to connect to Ethereum node."

FUNDING_PRIVATE_KEY = os.getenv("PRIVATE_KEY")
CONTRACT_ABI = [
        {
            "inputs": [{"internalType": "string", "name": "message", "type": "string"}],
            "name": "startChat",
            "outputs": [{"internalType": "uint256", "name": "", "type": "uint256"}],
            "stateMutability": "nonpayable",
            "type": "function"
        }
    ]
CONTRACT_ADDRESS = "0x79466c37e35d4592a1dEb35faf17732ea2889D06"

def prepare_transactions(file_path):
    message = "Say 3 dog names!"
    contract = w3.eth.contract(address=CONTRACT_ADDRESS, abi=CONTRACT_ABI)
    signed_transactions = []
    with open(file_path, "r") as file:
        wallets = json.load(file)

    for wallet in wallets:
        nonce = w3.eth.get_transaction_count(wallet["address"])
        tx = contract.functions.startChat(message).build_transaction({
            'chainId': 1,  # Adjust for your target network
            'gas': 2000000,
            'gasPrice':w3.to_wei('50', 'gwei'),
            'nonce': nonce,
            'chainId': int(os.getenv("CHAIN_ID")),
        })
        signed_tx = w3.eth.account.sign_transaction(tx, wallet["private_key"])
        sending_address = w3.eth.account.from_key(wallet["private_key"]).address
        signed_transactions.append({"wallet": sending_address, "raw_transaction": signed_tx.rawTransaction.hex(), "tx_hash": signed_tx.hash.hex()})
    
    with open("data/signed_transactions.json", "w") as file:
        json.dump(signed_transactions, file, indent=4)

    print("Transactions have been prepared and signed.")


def main():
    wallets_file_path = "data/eth_wallets.json"
    prepare_transactions(wallets_file_path)

if __name__ == "__main__":
    main()
