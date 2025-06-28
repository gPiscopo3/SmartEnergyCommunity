// registerEnrollUser.js
'use strict';

const FabricCAServices = require('fabric-ca-client');
const { Wallets } = require('fabric-network');
const fs = require('fs');
const path = require('path');

async function main() {
    const ccp = JSON.parse(fs.readFileSync(path.resolve(__dirname, 'connection-org1.json'), 'utf8'));

    const caInfo = ccp.certificateAuthorities['ca.org1.example.com'];
    const ca = new FabricCAServices(caInfo.url, { trustedRoots: caInfo.tlsCACerts.pem, verify: false }, caInfo.caName);

    const wallet = await Wallets.newFileSystemWallet('./wallet');
    if (await wallet.get('Bob')) {
        console.log('Bob già presente');
        return;
    }

    const adminIdentity = await wallet.get('admin');
    if (!adminIdentity) {
        console.error('Admin non trovato! Enrolla prima con enrollAdmin.js');
        return;
    }

    const provider = wallet.getProviderRegistry().getProvider(adminIdentity.type);
    const adminUser = await provider.getUserContext(adminIdentity, 'admin');

    const secret = await ca.register(
        {
            affiliation: 'org1.department1',
            enrollmentID: 'Bob',
            role: 'client'
        },
        adminUser
    );

    const enrollment = await ca.enroll({
        enrollmentID: 'Bob',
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
    await wallet.put('Bob', userIdentity);
    console.log('Bob registrato & enrollato con successo');
}

main();
