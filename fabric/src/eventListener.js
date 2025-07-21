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

        // Aggiungi il listener per gli eventi del contract
        await contract.addContractListener(
            async (event) => {
                console.log(`Evento ricevuto: ${event.eventName} - payload: ${event.payload.toString()}`); // <--- AGGIUNGI QUESTO
                switch (event.eventName) {
                    case 'ScheduleRegistered':
                        try {
                            const [user, date] = event.payload.toString().split('|');
                            console.log(`ScheduleRegistered: user=${user}, date=${date}`);
                        } catch (err) {
                            console.error('Errore nel listener ScheduleRegistered:', err);
                        }
                        break;
                    case 'ConsumptionReported':
                        try {
                            const parts = event.payload.toString().split('|');
                            const [user, date, slot, consumed] = parts;
                            if (parts.length > 4 && parts[4] === 'PENALTY') {
                                const [limit, totalConsumed] = [parts[5], parts[6]];
                                console.log(`ConsumptionReported: user=${user}, date=${date}, slot=${slot}, consumed=${consumed} (PENALTY: limit=${limit}, totalConsumed=${totalConsumed})`);
                            } else {
                                console.log(`ConsumptionReported: user=${user}, date=${date}, slot=${slot}, consumed=${consumed}`);
                            }
                        } catch (err) {
                            console.error('Errore nel listener ConsumptionReported:', err);
                        }
                        break;
                    case 'PenaltyDetected':
                        try {
                            const [user, date, slot, limit, consumed] = event.payload.toString().split('|');
                            console.log(`PenaltyDetected: user=${user}, date=${date}, slot=${slot}, limit=${limit}, consumed=${consumed}`);
                        } catch (err) {
                            console.error('Errore nel listener PenaltyDetected:', err);
                        }
                        break;
                    case 'ScheduleDeleted':
                        try {
                            const [user, date] = event.payload.toString().split('|');
                            console.log(`ScheduleDeleted: user=${user}, date=${date}`);
                        } catch (err) {
                            console.error('Errore nel listener ScheduleDeleted:', err);
                        }
                        break;
                    case 'ScheduleUpdated':
                        try {
                            const [user, date, slot, newLimit] = event.payload.toString().split('|');
                            console.log(`ScheduleUpdated: user=${user}, date=${date}, slot=${slot}, new_limit=${newLimit}`);
                        } catch (err) {
                            console.error('Errore nel listener ScheduleUpdated:', err);
                        }
                        break;
                    default:
                        console.log(`Evento sconosciuto: ${event.eventName}`);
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