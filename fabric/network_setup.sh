#!/bin/bash

# This script is used to set up the Smart Energy Community Hyperledger Fabric network.

# Exit on error
set -e

# Variables
CC_NAME="smartenergycommunity"
CC_PATH="../../fabric/chaincode/"
CC_LANG="go"
CC_CHANNEL=""smartenergychannel""

# Setting up the network...
echo -e "\033[1;33mSetting up the Smart Energy Community Hyperledger Fabric network...\033[0m"

../fabric-samples/test-network/network.sh down
# Clean up previous wallet and connection files
rm -rf src/wallet
rm -rf src/connection-org1.json

../fabric-samples/test-network/network.sh up createChannel -c $CC_CHANNEL -ca

echo -e "\033[1;33mSmart Energy Community Hyperledger Fabric network and channel '$CC_CHANNEL' created successfully.\033[0m"

# Copy the connection-org1.json file to src directory
echo -e "\033[1;33mCopying connection-org1.json file...\033[0m"

cp ../fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/connection-org1.json src

# Deploy the hyperledger fabric chaincode
echo -e "\033[1;33mDeploying chaincode...\033[0m"

../fabric-samples/test-network/network.sh deployCC \
    -ccn "$CC_NAME" \
    -ccp "$CC_PATH" \
    -ccl "$CC_LANG" \
    -c "$CC_CHANNEL"

echo -e "\033[1;33mChaincode '$CC_NAME' deployed successfully on channel '$CC_CHANNEL'.\033[0m"

# Enroll the admin user
echo -e "\033[1;33mEnrolling the admin user...\033[0m"

cd src
node enrollAdmin.js

# Register and enroll the users
echo -e "\033[1;33mRegistering and enrolling the users...\033[0m"
node registerEnrollUser.js 5

