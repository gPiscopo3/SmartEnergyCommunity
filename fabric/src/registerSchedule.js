const { Gateway, Wallets } = require('fabric-network');
const path = require('path');
const fs = require('fs');

async function main() {
    try {
        // Carica la connessione al network
        const ccpPath = path.resolve(__dirname, 'connection-org1.json');
        const ccp = JSON.parse(fs.readFileSync(ccpPath, 'utf8'));

        // Carica il wallet e l'identità admin
        const walletPath = path.join(process.cwd(), 'wallet');
        const wallet = await Wallets.newFileSystemWallet(walletPath);

        const identity = await wallet.get('admin');
        if (!identity) {
            console.log('Identità admin non trovata nel wallet');
            return;
        }

        // Connessione al gateway
        const gateway = new Gateway();
        await gateway.connect(ccp, {
            wallet,
            identity: 'admin',
            discovery: { enabled: true, asLocalhost: true }
        });

        // Ottieni il network e il contract
        const network = await gateway.getNetwork('smartenergychannel');
        const contract = network.getContract('smartenergycommunity');

        // Parametri per la schedule
        // Ottieni l'ID dell'utente dal certificato nel wallet (client3)
        const x509Identity = await wallet.get('client3');
        if (!x509Identity) {
            console.log('Identità client3 non trovata nel wallet');
            return;
        }
        
        // Definisci l'utente e i parametri della schedule
        const privateKeyPem = x509Identity.credentials.privateKey.toString('utf8');
        const user = privateKeyPem
            .replace(/-----BEGIN PRIVATE KEY-----/, '')
            .replace(/-----END PRIVATE KEY-----/, '')
            .replace(/\r?\n|\r/g, '')
            .trim();
        const date = '2025-07-02'; // formato YYYY-MM-DD
        const slotIndices = [1, 2, 3]; // esempio: slot 1, 2, 3
        const kwhLimits = [10, 15, 20]; // limiti per ogni slot

        // Serializza gli array come richiesto dal contratto
        const slotIndicesJSON = JSON.stringify(slotIndices);
        const kwhLimitsJSON = JSON.stringify(kwhLimits);

        // Invoca la funzione RegisterSchedule
        console.log('Invocazione RegisterSchedule...');
        await contract.submitTransaction(
            'RegisterSchedule',
            user,
            date,
            slotIndicesJSON,
            kwhLimitsJSON
        );
        console.log('Schedule registrata con successo per', user);

        // Disconnetti il gateway
        await gateway.disconnect();
    } catch (error) {
        console.error(`Errore: ${error}`);
        process.exit(1);
    }
}

main();