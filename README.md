# SmartEnergyCommunity

SmartEnergyCommunity è un progetto per la simulazione e gestione di una Comunità Energetica Rinnovabile (CER) tramite blockchain. Il sistema permette di registrare, monitorare e verificare i consumi energetici degli utenti sfruttando smart contract sia su Hyperledger Fabric che su Ethereum. Include strumenti per il deploy, la gestione degli scheduling energetici e la reportistica dei consumi, con esempi di client.

## Hyperledger Fabric

Questa sezione descrive il setup e l'utilizzo di Hyperledger Fabric per il progetto.

### Prerequisiti

- [Go](https://golang.org/dl/) (versione 1.18 o superiore)
- [Node.js](https://nodejs.org/en/download/) (versione 14.x o 16.x)
- [Docker](https://www.docker.com/)
- [Docker Compose](https://docs.docker.com/compose/)
- [Git](https://git-scm.com/downloads)
- [Visual Studio Code](https://code.visualstudio.com/) con estensione [Remote - Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

## Ethereum

Questa sezione descrive il setup e l'utilizzo di Ethereum per il progetto.

### Prerequisiti

- [Docker](https://www.docker.com/)
- [Docker Compose](https://docs.docker.com/compose/)
- [Ganache](https://www.trufflesuite.com/ganache) (per la blockchain locale)
- [Git](https://git-scm.com/downloads)
- [Visual Studio Code](https://code.visualstudio.com/) con estensione [Remote - Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

## Utilizzo della simulazione Ethereum

Per avviare la simulazione su Ethereum, segui questi passaggi:

### 1. Avvio dell’ambiente

Esegui il comando seguente per buildare e avviare tutti i servizi necessari tramite Docker Compose:

```sh
docker compose -f .\ethereum-compose.yml up
```

Si consiglia di utilizzare una rete Ganache deterministica, così da mantenere costanti gli indirizzi degli account tra diversi avvii.

### 2. Interazione con la simulazione

Dopo che tutti i servizi sono attivi, puoi interagire con il sistema in due modi principali:

#### a) Impostare uno scheduler per un utente

Utilizza il comando seguente per assegnare uno scheduling energetico a un utente:

```sh
docker compose -f .\ethereum-compose.yml run --rm set_schedule \
  --user_account <chiave pubblica dell'account utente> \
  --schedule_date <data in formato YYYYMMDD> \
  --slot_indices <indici degli slot temporali, es: 0,1,2,3,4,5> \
  --kwh_limits <limiti di kWh per ciascuno slot, es: 2,3,1,4,2,3>
```

> **Nota:** Le dimensioni degli array `slot_indices` e `kwh_limits` devono coincidere, altrimenti lo scheduling non verrà pubblicato sul contratto.

#### b) Simulare un ciclo di consumi

Per pubblicare i consumi di un utente, esegui:

```sh
docker compose -f .\ethereum-compose.yml run --rm smart_meter \
  --private-key <chiave privata dell'utente> \
  --date <data in formato YYYYMMDD> \
  --slots <numero di slot da pubblicare> \
  --writes-for-slot <numero di scritture per slot>
```

> **Nota:** Per poter pubblicare i consumi in una determinata giornata, deve essere già stato impostato uno scheduling per quell’utente in quella data, con lo stesso numero di slot specificato nel comando. In caso contrario, la pubblicazione dei consumi non sarà accettata dal contratto.

### 3. Monitoraggio degli eventi

Puoi monitorare il funzionamento e gli eventi emessi dal sistema direttamente dalla console Docker, osservando i log dell’event listener per verificare le operazioni effettuate.
