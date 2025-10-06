from web3 import Web3
import json
from flask import Flask, jsonify
import os

# Connessione a Ganache tramite variabile d'ambiente http://host.docker.internal:8545
ganache_url = os.environ.get("GANACHE_URL", "http://127.0.0.1:8545")
web3 = Web3(Web3.HTTPProvider(ganache_url))

# Verifica della connessione
if web3.is_connected():
    print("Connected to Ganache...")
else:
    print("Failed to connect to Ganache")
    exit(1)

# Caricamento dell'ABI e del bytecode del contratto ottenuti mediante Remix IDE
with open('ethereum/contract/EnergyContractFactoryAbi.json', 'r') as abi_file:
    contract_abi = json.load(abi_file)

with open('ethereum/contract/EnergyContractFactoryBytecode.txt', 'r') as byte_code_file:
    contract_bytecode = byte_code_file.read().strip()

# Utilizziamo il primo account di Ganache per creare il contratto
account = web3.eth.accounts[0]
private_key = "0x4f3edf983ac636a65a842ce7c78d9aa706d3b113bce9c46f30d7d21715b23b1d"

# Creazione dell'istanza del contratto
smart_contract = web3.eth.contract(abi=contract_abi, bytecode=contract_bytecode)

# Stima del gas necessario per il deployment del contratto
try:
    estimated_gas = smart_contract.constructor().estimate_gas({"from": account})
except Exception as e:
    print(f"Error estimating gas: {e}")
    exit(1)

# Costruzione della transazione per il deployment del contratto
txn = smart_contract.constructor().build_transaction({
    'from': account,
    'nonce': web3.eth.get_transaction_count(account),
    'gas': estimated_gas + 100000, # margine di sicurezza
    'gasPrice': web3.to_wei('20', 'gwei')
})

# Firma della transazione
signed_txn = web3.eth.account.sign_transaction(txn, private_key)

# Invio della transazione
txn_hash = web3.eth.send_raw_transaction(signed_txn.raw_transaction)
print(f"Transaction sent with hash: {txn_hash.hex()}")

# Attesa della conferma della transazione
txn_receipt = web3.eth.wait_for_transaction_receipt(txn_hash)
print(f"Transaction confirmed in block: {txn_receipt.blockNumber}")
print(f"Contract deployed at address: {txn_receipt.contractAddress}")
print("Contract deployment successful!")
print()

# Salva su JSON
deployment_info = {
    "contractAddress": txn_receipt.contractAddress
}

with open('deployment.json', 'w') as f:
    json.dump(deployment_info, f, indent=2)
print("Deployment info saved to deployment.json")

# Espone deployment.json tramite una semplice API REST usando Flask
app = Flask(__name__)

@app.route('/deployment', methods=['GET'])
def get_deployment():
    with open('deployment.json', 'r') as f:
        data = json.load(f)
    return jsonify(data)

if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000)
