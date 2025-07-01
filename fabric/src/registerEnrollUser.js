// registerEnrollUser.js
'use strict';

const FabricCAServices = require('fabric-ca-client');
const { Wallets } = require('fabric-network');
const fs = require('fs');
const path = require('path');

async function main() {
    // Prendi il numero di utenti dalla linea di comando
    const numUsers = parseInt(process.argv[2], 10) || 1;

    const ccp = JSON.parse(fs.readFileSync(path.resolve(__dirname, 'connection-org1.json'), 'utf8'));

    const caInfo = ccp.certificateAuthorities['ca.org1.example.com'];
    const ca = new FabricCAServices(caInfo.url, { trustedRoots: caInfo.tlsCACerts.pem, verify: false }, caInfo.caName);

    const wallet = await Wallets.newFileSystemWallet('./wallet');

    const adminIdentity = await wallet.get('admin');
    if (!adminIdentity) {
        console.error('Admin non trovato! Enrolla prima con enrollAdmin.js');
        return;
    }

    const provider = wallet.getProviderRegistry().getProvider(adminIdentity.type);
    const adminUser = await provider.getUserContext(adminIdentity, 'admin');

    function sleep(ms) {
        return new Promise(resolve => setTimeout(resolve, ms));
    }

    for (let i = 1; i <= numUsers; i++) {
        const userId = `Client${i}`;
        if (await wallet.get(userId)) {
            console.log(`${userId} già presente`);
            continue;
        }

        const secret = await ca.register(
            {
                affiliation: 'org1.department1',
                enrollmentID: userId,
                role: 'client'
            },
            adminUser
        );

        const enrollment = await ca.enroll({
            enrollmentID: userId,
            enrollmentSecret: secret
        });

        const userIdentity = {
            credentials: {
                certificate: enrollment.certificate,
                privateKey: enrollment.key.toBytes(),
            },
            mspId: 'Org1MSP',
            type: 'X.509',
        };
        await wallet.put(userId, userIdentity);
        console.log(`${userId} registrato & enrollato con successo`);

        if (i < numUsers) {
            await sleep(5000); // Attendi 5 secondi tra un ciclo e l'altro
        }
    }
}

main();
