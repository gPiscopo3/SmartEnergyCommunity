// enrollAndRegister.js
'use strict';

const FabricCAServices = require('fabric-ca-client');
const { Wallets } = require('fabric-network');
const fs = require('fs');
const path = require('path');

async function main() {
    const ccpPath = path.resolve(__dirname, 'network', 'connection-org1.json');
    const ccp = JSON.parse(fs.readFileSync(ccpPath, 'utf8'));

    const caInfo = ccp.certificateAuthorities['ca.org1.example.com'];
    const caTLSCACerts = caInfo.tlsCACerts.pem;
    const ca = new FabricCAServices(
        caInfo.url,
        { trustedRoots: caTLSCACerts, verify: false },
        caInfo.caName
    );

    const wallet = await Wallets.newFileSystemWallet('./wallet');

    // Funzione per l'enrollment dell'admin
    async function enrollAdmin() {
        if (await wallet.get('admin')) {
            console.log('Admin già presente nel wallet.');
            return;
        }

        const enrollment = await ca.enroll({
            enrollmentID: 'admin',
            enrollmentSecret: 'adminpw'
        });
        const x509Identity = {
            credentials: {
                certificate: enrollment.certificate,
                privateKey: enrollment.key.toBytes(),
            },
            mspId: 'Org1MSP',
            type: 'X.509',
        };
        await wallet.put('admin', x509Identity);
        console.log('Admin registrato e importato nel wallet con successo.');
    }

    // Funzione per la registrazione e l'enrollment degli utenti
    async function registerEnrollUsers(numUsers) {
        const adminIdentity = await wallet.get('admin');
        if (!adminIdentity) {
            console.error('Admin non trovato! Esegui prima l\'enrollment dell\'admin.');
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
                console.log(`${userId} già presente.`);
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
            console.log(`${userId} registrato ed enrollato con successo.`);

            if (i < numUsers) {
                await sleep(5000); // Attendi 5 secondi tra un ciclo e l'altro
            }
        }
    }

    // Esegui prima l'enrollment dell'admin
    await enrollAdmin();

    // Prendi il numero di utenti dalla linea di comando, di default 1
    const numUsers = parseInt(process.argv[2], 10) || 1;

    // Poi registra ed enrolla gli utenti
    await registerEnrollUsers(numUsers);
}

main();