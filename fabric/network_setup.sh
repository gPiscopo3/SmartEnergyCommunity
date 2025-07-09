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
rm -rf src/network

../fabric-samples/test-network/network.sh up createChannel -c $CC_CHANNEL -ca

echo -e "\033[1;33mSmart Energy Community Hyperledger Fabric network and channel '$CC_CHANNEL' created successfully.\033[0m"

# Copy the connection-org1.json file to src directory
echo -e "\033[1;33mCopying connection-org1.json file...\033[0m"

mkdir -p src/network
cp ../fabric-samples/test-network/organizations/peerOrganizations/org1.example.com/connection-org1.json src/network/

jq '
  .peers["peer0.org1.example.com"].url |= sub("localhost"; "peer0.org1.example.com") |
  .certificateAuthorities["ca.org1.example.com"].url |= sub("localhost"; "ca_org1")
' src/network/connection-org1.json > src/network/connection-org1-fixed.json

mv src/network/connection-org1-fixed.json src/network/connection-org1.json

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
node enrollAndRegister.js 9

echo -e "\033[1;33mAdmin user and client users enrolled successfully.\033[0m"