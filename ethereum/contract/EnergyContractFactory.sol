// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

import "./EnergyContract.sol";

// Factory per la creazione e gestione di contratti EnergyContract individuali per ogni utente
contract EnergyContractFactory {
    // Indirizzo dell'owner che può creare nuovi contratti
    address public owner;

    // Mappatura: utente => indirizzo del suo contratto EnergyContract
    mapping(address => address) public userContracts;

    // Evento emesso quando viene creato un nuovo contratto per un utente
    event ContractCreated(address indexed user, address contractAddress);

    // Modificatore per limitare l'accesso solo all'owner
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner");
        _;
    }

    // Il deployer del contratto diventa l'owner della factory
    constructor() {
        owner = msg.sender;
    }

    /**
     * @dev Crea un nuovo contratto EnergyContract per l'utente specificato.
     *      Può essere chiamata solo dall'owner.
     *      Salva l'indirizzo del nuovo contratto nella mappatura e emette un evento.
     * @param user Indirizzo dell'utente per cui creare il contratto.
     * @return address Indirizzo del nuovo contratto creato.
     */
    function createContract(address user) external onlyOwner returns (address) {
        require(userContracts[user] == address(0), "Already exists");
        EnergyContract community = new EnergyContract(owner, user);
        userContracts[user] = address(community);
        emit ContractCreated(user, address(community));
        return address(community);
    }

    /**
     * @dev Restituisce l'indirizzo del contratto EnergyContract associato a un utente.
     * @param user Indirizzo dell'utente.
     * @return address Indirizzo del contratto associato.
     */
    function getCommunity(address user) external view returns (address) {
        return userContracts[user];
    }
}