# README.md

# Python Client per Smart Contract Ethereum

Questo progetto contiene un client Python per il deploy, la gestione e la simulazione di uno smart contract per una Comunità Energetica Rinnovabile (CER) su una blockchain Ethereum locale (Ganache).

## Struttura del progetto

```
python-client/
│
├── contracts/              # ABI e bytecode del contratto
├── deployment/             # File generati dal deploy
├── src/                    # Codice
├── requirements.txt
├── Dockerfile
├── docker-compose.yml
├── README.md
└── .dockerignore
```

## Prerequisiti

- [Docker](https://www.docker.com/)
- [Docker Compose](https://docs.docker.com/compose/)
- [Ganache](https://archive.trufflesuite.com/ganache/)