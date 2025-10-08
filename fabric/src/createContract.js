const { Gateway, Wallets } = require('fabric-network');
const path = require('path');
const fs = require('fs');

async function getUserIdFromChaincode(wallet, ccp, identityLabel) {
    const gateway = new Gateway();
    try {
        await gateway.connect(ccp, {
            wallet,
            identity: identityLabel,
            discovery: { enabled: true, asLocalhost: false }
        });
        const network = await gateway.getNetwork('smartenergychannel');
        const contract = network.getContract('smartenergycommunity');
        const userId = await contract.evaluateTransaction('GetSubmittingClientIdentityPublic');
        return userId.toString();
    } finally {
        await gateway.disconnect();
    }
}

async function main() {
    try {
        // Carica la connessione al network
        const ccpPath = path.resolve(__dirname, 'network', 'connection-org1.json');
        const ccp = JSON.parse(fs.readFileSync(ccpPath, 'utf8'));

        // Carica il wallet
        const walletPath = path.join(process.cwd(), 'wallet');
        const wallet = await Wallets.newFileSystemWallet(walletPath);

        // Leggi le variabili da riga di comando
        const args = process.argv.slice(2);
        if (args.length < 1) {
            console.log('Uso: node createContract.js <clientName>');
            process.exit(1);
        }
        const clientName = args[0];

        const clientId = await wallet.get(clientName);
        if (!clientId) {
            console.log('Identità ' + clientName + ' non trovata nel wallet');
            return;
        }

        // Ottieni l'userId reale dal chaincode (come fa registerSchedule.js)
        const userId = await getUserIdFromChaincode(wallet, ccp, clientName);
        console.log('UserId ottenuto per ' + clientName + ':', userId);

        // Impersonifica admin per creare il contratto
        const adminId = await wallet.get('admin');
        if (!adminId) {
            console.log('Identità admin non trovata nel wallet');
            return;
        }
        const gateway = new Gateway();
        await gateway.connect(ccp, {
            wallet,
            identity: 'admin',
            discovery: { enabled: true, asLocalhost: false }
        });
        const network = await gateway.getNetwork('smartenergychannel');
        const contract = network.getContract('smartenergycommunity');

        console.log('Invocazione CreateContract...');
        await contract.submitTransaction('CreateContract', userId);
        console.log('Contratto creato con successo per', userId);

        await gateway.disconnect();
    } catch (error) {
        console.error(`Errore: ${error}`);
        process.exit(1);
    }
}

main();