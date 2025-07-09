const { Gateway, Wallets } = require('fabric-network');
const path = require('path');
const fs = require('fs');

async function main() {
    try {
        // Carica la connessione al network
        const ccpPath = path.resolve(__dirname, 'network', 'connection-org1.json');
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
            discovery: { enabled: true, asLocalhost: false }
        });

        // Ottieni il network e il contract
        const network = await gateway.getNetwork('smartenergychannel');
        const contract = network.getContract('smartenergycommunity');

        // Esegui InitLedger
        console.log('Invocazione InitLedger...');
        await contract.submitTransaction('InitLedger');
        console.log('InitLedger eseguito con successo.');

        // Disconnetti il gateway
        gateway.disconnect();

        // Salva su file il risultato
        const result = {
            status: 'success',
            message: 'InitLedger eseguito con successo.',
            timestamp: new Date().toISOString()
        };
        const resultPath = path.join('network/', 'initLedgerResult.json');
        fs.writeFileSync(resultPath, JSON.stringify(result, null, 2));
        console.log(`Risultato salvato in ${resultPath}`);

    } catch (error) {
        console.error(`Errore: ${error}`);
        process.exit(1);
    }
}

main();