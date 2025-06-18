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

# Recupero l'indirizzo dell'indirizzo del contratto e l'ABI
contract_url = os.environ.get("CONTRACT_URL", "http://127.0.0.1:8000/deployment")
response = requests.get(contract_url)
deployment_info = response.json()

contract_address = deployment_info['contractAddress']
print(f"Contract address loaded: {contract_address}")

with open('ethereum/contract/contract_abi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

contract_address = deployment_info['contractAddress']
print(f"Contract address loaded: {contract_address}")

contract = web3.eth.contract(address=contract_address, abi=contract_abi)

# Parser per i parametri da linea di comando
# Esempio di utilizzo:
# python .\src\smart_meter.py --private-key 0x6cbed15c793ce57650b9877cf6fa156fbef513c4e6134f022a85b1ffdd59b2a1 --date 20250605 --slots 4 --writes-for-slot 4
# python .\src\smart_meter.py --private-key 0x6370fd033278c143179d81c5526140625662b8daa446c22ee2d73db3707e620c --date 20250605 --slots 4 --writes-for-slot 4
parser = argparse.ArgumentParser(description="Smart Meter Consumption Reporter")
parser.add_argument('--private-key', type=str, required=True, help='Private key dell\'account')
parser.add_argument('--date', type=int, required=True, help='Data nel formato YYYYMMDD')
parser.add_argument('--slots', type=int, default=4, help='Numero di slot')
parser.add_argument('--writes-for-slot', type=int, default=4, help='Numero di report per slot')
args = parser.parse_args()

# Caricamento dell'utente e dei parametri per il report del consumo
private_key = args.private_key
account = web3.eth.account.from_key(private_key).address
date = args.date
slots = args.slots
writes_for_slot = args.writes_for_slot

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