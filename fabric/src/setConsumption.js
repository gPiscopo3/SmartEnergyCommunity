// client.js - Invoca ReportConsumption su SmartEnergyCommunity

const { Gateway, Wallets } = require('fabric-network');
const path = require('path');
const fs = require('fs');

function getRandomInt(min, max) {
    return Math.floor(Math.random() * (max - min + 1)) + min;
}

async function main() {
    try {
        // Carica la connessione al network
        const ccpPath = path.resolve(__dirname, 'network', 'connection-org1.json'); // Modifica il path se necessario
        const ccp = JSON.parse(fs.readFileSync(ccpPath, 'utf8'));

        // Setup wallet e identity
        const walletPath = path.join(process.cwd(), 'wallet');
        const wallet = await Wallets.newFileSystemWallet(walletPath);

        // Parametri da linea di comando
        // node setConsuption.js <clientName> <date> <slots> <writesForSlot>
        const [,, clientName, date, slots, writesForSlot] = process.argv;
        if (!clientName || !date || !slots || !writesForSlot) {
            console.log('Usage: node setConsuption.js <clientName> <date> <slots> <writesForSlot>');
            console.log('Esempio: node setConsuption.js client3 2024-06-10 4 4');
            process.exit(1);
        }

        const identity = await wallet.get(clientName); // Cambia con il nome della tua identity
        if (!identity) {
            console.log('Identity ' + clientName + ' non trovata nel wallet');
            return;
        }

        // Connessione gateway
        const gateway = new Gateway();
        await gateway.connect(ccp, {
            wallet,
            identity: clientName, // Cambia se necessario
            discovery: { enabled: true, asLocalhost: false }
        });

        // Ottieni il network e il contract
        const network = await gateway.getNetwork('smartenergychannel'); // Cambia con il nome del tuo channel
        const contract = network.getContract('smartenergycommunity'); // Cambia con il nome del tuo chaincode

        // Ciclo su slot e report
        for (let slot = 1; slot <= parseInt(slots); slot++) {
            console.log(`Reporting consumption for date ${date}, slot ${slot}...`);
            for (let i = 0; i < parseInt(writesForSlot); i++) {
                const consumed = getRandomInt(1, 10); // Consumo casuale tra 1 e 10
                console.log(`Reporting consumption for date ${date}, slot ${slot}, consumed ${consumed} kWh`);
                try {
                    await contract.submitTransaction('ReportConsumption', date, slot.toString(), consumed.toString());
                    console.log('Transazione completata.');
                } catch (error) {
                    console.error(`Errore durante la transazione: ${error}`);
                    process.exit(1); // Termina il programma in caso di errore
                }
                await new Promise(resolve => setTimeout(resolve, 5000)); // Attesa 5 secondi
            }
        }

        // Disconnessione
        await gateway.disconnect();
    } catch (error) {
        console.error(`Errore: ${error}`);
        process.exit(1);
    }
}

main();