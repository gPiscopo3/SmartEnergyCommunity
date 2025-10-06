from web3 import Web3
import os
import requests
import json
import sys
import argparse

# Connessione a Ganache
ganache_url = os.environ.get("GANACHE_URL", "http://127.0.0.1:8545")
web3 = Web3(Web3.HTTPProvider(ganache_url))

if web3.is_connected():
    print("Connected to Ganache...")
else:
    print("Failed to connect to Ganache")
    exit(1)

# ABI e address del contratto Factory
with open('ethereum/contract/EnergyContractFactoryAbi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

contract_url = os.environ.get("CONTRACT_URL", "http://127.0.0.1:5000/deployment")
response = requests.get(contract_url)
deployment_info = response.json()
factory_address = deployment_info['contractAddress']

# Account owner (primo account Ganache)
owner = web3.eth.accounts[0]

# python deployUserContract.py 0x1234567890abcdef1234567890abcdef12345678
parser = argparse.ArgumentParser(description="Deploy a new EnergyContract for a user.")
parser.add_argument("user_account_address", help="The Ethereum account address of the user")
args = parser.parse_args()

user = args.user_account_address

factory = web3.eth.contract(address=factory_address, abi=contract_abi)

# Crea un nuovo contratto EnergyContract per l'utente
tx_hash = factory.functions.createContract(user).transact({'from': owner})
tx_receipt = web3.eth.wait_for_transaction_receipt(tx_hash)

# Ottieni l'indirizzo del nuovo contratto
contract_created_event = factory.events.ContractCreated().process_receipt(tx_receipt)
energy_contract_address = contract_created_event[0]['args']['contractAddress']

print("Nuovo contratto EnergyContract creato:", energy_contract_address)