const { Gateway, Wallets } = require('fabric-network');
const path = require('path');
const fs = require('fs');

async function main() {
    try {
        // Carica la connessione al network
        const ccpPath = path.resolve(__dirname, 'network', 'connection-org1.json');
        const ccp = JSON.parse(fs.readFileSync(ccpPath, 'utf8'));

        // Carica il wallet e l'identità
        const walletPath = path.join(process.cwd(), 'wallet');
        const wallet = await Wallets.newFileSystemWallet(walletPath);

        const clientName = 'admin'; // Nome del client da cui ascoltare gli eventi
        const identity = await wallet.get(clientName);
        if (!identity) {
            console.log(`Identità ${clientName} non trovata nel wallet`);
            return;
        }

        // Connessione al gateway
        const gateway = new Gateway();
        await gateway.connect(ccp, {
            wallet,
            identity: clientName,
            discovery: { enabled: true, asLocalhost: false }
        });

        // Ottieni il network e il contract
        const network = await gateway.getNetwork('smartenergychannel');
        const contract = network.getContract('smartenergycommunity');

        console.log('In ascolto degli eventi dal chaincode...');

        // Listener aggiornato per tutti gli eventi
        await contract.addContractListener(
            async (event) => {
                console.log(`Evento ricevuto: ${event.eventName}`);
                const parts = event.payload.toString().split('|');
                switch (event.eventName) {
                    case 'ContractCreated':
                        // contractID|userID|ownerID|isActive
                        if (parts.length === 4) {
                            const [contractID, userID, ownerID, isActive] = parts;
                            console.log(`ContractCreated: contractID=${contractID}, userID=${userID}, ownerID=${ownerID}, isActive=${isActive} \n`);
                        }
                        break;
                    case 'ScheduleRegistered':
                        // contractID|user|date
                        if (parts.length === 3) {
                            const [contractID, user, date] = parts;
                            console.log(`ScheduleRegistered: contractID=${contractID}, user=${user}, date=${date} \n`);
                        }
                        break;
                    case 'ConsumptionReported':
                        // contractID|user|date|slot|consumed
                        if (parts.length === 6) {
                            const [contractID, user, date, slot, limit, consumed] = parts;
                            console.log(`ConsumptionReported: contractID=${contractID}, user=${user}, date=${date}, slot=${slot}, limit=${limit}, consumed=${consumed} \n`);
                        }
                        break;
                    case 'PenaltyDetected':
                        // contractID|user|date|slot|limit|consumed
                        if (parts.length === 6) {
                            const [contractID, user, date, slot, limit, consumed] = parts;
                            console.log(`PenaltyDetected: contractID=${contractID}, user=${user}, date=${date}, slot=${slot}, limit=${limit}, consumed=${consumed} \n`);
                        }
                        break;
                    case 'ScheduleDeleted':
                        // user|date
                        if (parts.length === 2) {
                            const [user, date] = parts;
                            console.log(`ScheduleDeleted: user=${user}, date=${date} \n`);
                        }
                        break;
                    case 'ScheduleUpdated':
                        // user|date|slot|newLimit
                        if (parts.length === 4) {
                            const [user, date, slot, newLimit] = parts;
                            console.log(`ScheduleUpdated: user=${user}, date=${date}, slot=${slot}, newLimit=${newLimit} \n`);
                        }
                        break;
                    default:
                        console.log(`Evento sconosciuto: ${event.eventName} \n`);
                }
            }
        );

        // Mantieni il processo in esecuzione
        process.stdin.resume();

    } catch (error) {
        console.error(`Errore: ${error}`);
        process.exit(1);
    }
}

main();