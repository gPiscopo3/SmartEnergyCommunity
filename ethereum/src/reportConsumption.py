import random
import time
import requests
from web3 import Web3
import json
import argparse
import os

# Script per reportare il consumo di energia da parte di un utente mediante uno smart meter

# Connessione a Ganache tramite variabile d'ambiente
ganache_url = os.environ.get("GANACHE_URL", "http://127.0.0.1:8545")
web3 = Web3(Web3.HTTPProvider(ganache_url))

if web3.is_connected():
    print("Connected to Ganache")
else:
    print("Failed to connect to Ganache")

# Esempio pratico:
# python src/smart_meter.py --private-key 0x123abc... --contract-address 0x456def... --date 20250605 --slots 4 --writes-for-slot 4
parser = argparse.ArgumentParser(description="Smart Meter Consumption Reporter")
parser.add_argument('--private-key', type=str, required=True, help='Private key dell\'account utente')
parser.add_argument('--contract-address', type=str, required=True, help='Indirizzo del contratto EnergyContract')
parser.add_argument('--date', type=int, required=True, help='Data di report nel formato YYYYMMDD')
parser.add_argument('--slots', type=int, default=4, help='Numero di slot temporali da processare')
parser.add_argument('--writes-for-slot', type=int, default=4, help='Numero di report di consumo da inviare per ogni slot')
args = parser.parse_args()

# Caricamento dell'utente e dei parametri per il report del consumo
private_key = args.private_key
account = web3.eth.account.from_key(private_key).address
date = args.date
slots = args.slots
writes_for_slot = args.writes_for_slot
contract_address = args.contract_address.strip()

print(f"Contract address loaded: {contract_address}")

with open('ethereum/contract/EnergyContractAbi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

contract = web3.eth.contract(address=contract_address, abi=contract_abi)

for slot in range(slots):

    print(f"Reporting consumption for date {date}, slot {slot}...")

    for i in range(writes_for_slot):
        consumed = random.randint(1, 10)  # Simulazione di un consumo casuale tra 1 e 10 kWh
        print(f"Reporting consumption for date {date}, slot {slot}, consumed {consumed} kWh")

        nonce = web3.eth.get_transaction_count(account)
        transaction = contract.functions.reportConsumption(date, slot, consumed).build_transaction({
            'from': account,
            'nonce': nonce,
            'gas': 20000000,
            'gasPrice': web3.to_wei('20', 'gwei')
        })

        signed_transaction = web3.eth.account.sign_transaction(transaction, private_key)
        transaction_hash = web3.eth.send_raw_transaction(signed_transaction.raw_transaction)
        print("Transaction sent...")
        try:
            receipt = web3.eth.wait_for_transaction_receipt(transaction_hash)
            if receipt.status == 1:
                print("Transaction successful!")
            else:
                print("Transaction failed!")
        except Exception as e:
            print(f"Error while waiting for transaction receipt: {e}")
        print()

        time.sleep(5)  # Attesa tra i report per evitare di inviare troppe transazioni in rapida successione