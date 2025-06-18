import os
from web3 import Web3
import json
import time
import requests

# Connessione a Ganache tramite variabile d'ambiente http://host.docker.internal:8545
ganache_url = os.environ.get("GANACHE_URL", "http://127.0.0.1:8545")
web3 = Web3(Web3.HTTPProvider(ganache_url))

if web3.is_connected():
    print("Connected to Ganache")
else:
    print("Failed to connect to Ganache")

with open('ethereum/contract/contract_abi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

contract_url = os.environ.get("CONTRACT_URL", "http://127.0.0.1:8000/deployment")
response = requests.get(contract_url)
deployment_info = response.json()

contract_address = deployment_info['contractAddress']
print(f"Contract address loaded: {contract_address}")
contract = web3.eth.contract(address=contract_address, abi=contract_abi)

# Create filters
schedule_registered_filter = contract.events.ScheduleRegistered.create_filter(from_block='latest')
consumption_reported_filter = contract.events.ConsumptionReported.create_filter(from_block='latest')
penalty_detected_filter = contract.events.PenaltyDetected.create_filter(from_block='latest')
schedule_deleted_filter = contract.events.ScheduleDeleted.create_filter(from_block='latest')
schedule_updated_filter = contract.events.ScheduleUpdated.create_filter(from_block='latest')

print("Listening for events...")
while True:
    # ScheduleRegistered
    for event in schedule_registered_filter.get_new_entries():
        user = event.args.user
        date = event.args.date
        print(f"ScheduleRegistered: user={user}, date={date}")

    # ConsumptionReported
    for event in consumption_reported_filter.get_new_entries():
        user = event.args.user
        date = event.args.date
        slot = event.args.slot
        consumed = event.args.consumed
        print(f"ConsumptionReported: user={user}, date={date}, slot={slot}, consumed={consumed}")

    # PenaltyDetected
    for event in penalty_detected_filter.get_new_entries():
        user = event.args.user
        date = event.args.date
        slot = event.args.slot
        limit = event.args.limit
        consumed = event.args.consumed
        print(f"PenaltyDetected: user={user}, date={date}, slot={slot}, limit={limit}, consumed={consumed}")

    # ScheduleDeleted
    for event in schedule_deleted_filter.get_new_entries():
        user = event.args.user
        date = event.args.date
        print(f"ScheduleDeleted: user={user}, date={date}")

    # ScheduleUpdated
    for event in schedule_updated_filter.get_new_entries():
        user = event.args.user
        date = event.args.date
        slot = event.args.slot
        new_limit = event.args.newLimit
        print(f"ScheduleUpdated: user={user}, date={date}, slot={slot}, new_limit={new_limit}")

    time.sleep(5)


