import os
from web3 import Web3
import json
import time
import threading

# Connessione a Ganache
ganache_url = os.environ.get("GANACHE_URL", "http://127.0.0.1:8545")
web3 = Web3(Web3.HTTPProvider(ganache_url))

# Carica ABI della Factory e dell'EnergyContract
with open('ethereum/contract/EnergyContractFactoryAbi.json', 'r') as abi_file:
    factory_abi = json.load(abi_file)
with open('ethereum/contract/EnergyContractAbi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

# Indirizzo della Factory (da variabile d'ambiente o altro)
factory_address = os.environ.get("FACTORY_ADDRESS")
factory = web3.eth.contract(address=factory_address, abi=factory_abi)

# Mantieni traccia dei contratti già ascoltati
listening_contracts = set()

def listen_energy_contract(contract_address):
    contract = web3.eth.contract(address=contract_address, abi=contract_abi)
    print(f"Started listener for contract: {contract_address}")

    # Crea filtri per gli eventi
    schedule_registered_filter = contract.events.ScheduleRegistered.create_filter(from_block='latest')
    consumption_reported_filter = contract.events.ConsumptionReported.create_filter(from_block='latest')
    penalty_detected_filter = contract.events.PenaltyDetected.create_filter(from_block='latest')
    schedule_deleted_filter = contract.events.ScheduleDeleted.create_filter(from_block='latest')
    schedule_updated_filter = contract.events.ScheduleUpdated.create_filter(from_block='latest')

    while True:
        for event in schedule_registered_filter.get_new_entries():
            date = event.args.date
            slots = list(event.args.slots)
            print(f"[{contract_address}] ScheduleRegistered: date={date}, slots={slots}")

        for event in consumption_reported_filter.get_new_entries():
            date = event.args.date
            slot = event.args.slot
            consumed = event.args.consumed
            print(f"[{contract_address}] ConsumptionReported: date={date}, slot={slot}, consumed={consumed}")

        for event in penalty_detected_filter.get_new_entries():
            date = event.args.date
            slot = event.args.slot
            limit = event.args.limit
            consumed = event.args.consumed
            print(f"[{contract_address}] PenaltyDetected: date={date}, slot={slot}, limit={limit}, consumed={consumed}")

        for event in schedule_deleted_filter.get_new_entries():
            date = event.args.date
            print(f"[{contract_address}] ScheduleDeleted: date={date}")

        for event in schedule_updated_filter.get_new_entries():
            date = event.args.date
            slot = event.args.slot
            new_limit = event.args.newLimit
            print(f"[{contract_address}] ScheduleUpdated: date={date}, slot={slot}, new_limit={new_limit}")

        time.sleep(5)

def listen_factory():
    print("Listening for new EnergyContract creations...")
    contract_created_filter = factory.events.ContractCreated.create_filter(from_block='latest')
    while True:
        for event in contract_created_filter.get_new_entries():
            user = event.args.user
            contract_address = event.args.contractAddress
            print(f"New EnergyContract created for user {user}: {contract_address}")
            if contract_address not in listening_contracts:
                listening_contracts.add(contract_address)
                # Avvia un thread per ascoltare gli eventi di questo contratto
                threading.Thread(target=listen_energy_contract, args=(contract_address,), daemon=True).start()
        time.sleep(5)

if __name__ == "__main__":
    listen_factory()
