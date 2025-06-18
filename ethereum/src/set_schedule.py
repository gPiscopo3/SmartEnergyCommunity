import requests
from web3 import Web3
import json
import argparse
import os

# Connessione a Ganache tramite variabile d'ambiente
ganache_url = os.environ.get("GANACHE_URL", "http://127.0.0.1:8545")
web3 = Web3(Web3.HTTPProvider(ganache_url))

# Verifica della connessione
if web3.is_connected():
    print("Connected to Ganache...")
else:
    print("Failed to connect to Ganache")
    exit(1)

# Utilizziamo il primo account di Ganache per creare il contratto (owner del contratto)
acc_number = os.environ.get("ACCOUNT_NUMBER", "0")
account = web3.eth.accounts[int(acc_number)]

private_key = os.environ.get("SCHEDULER_KEY")
if not private_key:
    print("SCHEDULER_KEY environment variable not set.")
    exit(1)

contract_url = os.environ.get("CONTRACT_URL", "http://127.0.0.1:8000/deployment")
response = requests.get(contract_url)
deployment_info = response.json()

contract_address = deployment_info['contractAddress']
print(f"Contract address loaded: {contract_address}")

with open('ethereum/contract/contract_abi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

# Creazione dell'istanza del contratto
contract = web3.eth.contract(address=contract_address, abi=contract_abi)

# Parametrizzazione degli input tramite argomenti da linea di comando
# Esempio di utilizzo:
# python .\src\set_schedule.py --user_account 0xFFcf8FDEE72ac11b5c542428B35EEF5769C409f0 --schedule_date 20250605 --slot_indices 0,1,2,3,4 --kwh_limits 10,15,20,25,30
# python .\src\set_schedule.py --user_account 0x22d491Bde2303f2f43325b2108D26f1eAbA1e32b --schedule_date 20250605 --slot_indices 0,1,2,3,4 --kwh_limits 15,10,35,20,25
parser = argparse.ArgumentParser(description="Register a schedule for a user.")
parser.add_argument("--user_account", required=True, help="Indirizzo dell'utente")
parser.add_argument("--schedule_date", type=int, required=True, help="Data della schedule (es. 20250605)")
parser.add_argument("--slot_indices", required=True, help="Indici degli slot separati da virgola (es. 0,1,2,3,4)")
parser.add_argument("--kwh_limits", required=True, help="Limiti di consumo kWh separati da virgola (es. 10,15,20,25,30)")
args = parser.parse_args()

user_account = args.user_account.strip()
schedule_date = args.schedule_date
slot_indices = [int(idx.strip()) for idx in args.slot_indices.split(",") if idx.strip()]
kwh_limits = [int(kwh.strip()) for kwh in args.kwh_limits.split(",") if kwh.strip()]

print(f"Registering schedule for user {user_account} on date {schedule_date} with slots {slot_indices} and limits {kwh_limits}")
print()

# Costruiamo la transazione per l'utente
user_txn = contract.functions.registerSchedule(
    user_account, schedule_date, slot_indices, kwh_limits
).build_transaction({
    'from': account,
    'nonce': web3.eth.get_transaction_count(account),
    'gas': 2000000,
    'gasPrice': web3.to_wei('20', 'gwei')
})

# Firma, invio e attesa della transazione per l'utente
user_signed_txn = web3.eth.account.sign_transaction(user_txn, private_key)

user_txn_hash = web3.eth.send_raw_transaction(user_signed_txn.raw_transaction)
print("User transaction sent...")

user_txn_receipt = web3.eth.wait_for_transaction_receipt(user_txn_hash)
print(f"User transaction confirmed in block: {user_txn_receipt.blockNumber}")
print("User schedule registered successfully!")