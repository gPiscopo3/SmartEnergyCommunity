// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

import "./EnergyContract.sol";

// La Factory è l'entità che formalizza la nascita dei singoli rapporti contrattuali.
// Offre una piattaforma per la creazione e la gestione di contratti energetici standardizzati
contract EnergyContractFactory {

    // Soggetto giuridico che propone il modello contrattuale, ovvero la CER
    address public owner;

    // Registro dei contratti, attesta che tra l'indirizzo dell'utente e l'indirizzo del contratto
    // esiste un vincolo giuridico
    mapping(address => address) public userContracts;

    // Evento che notifica la creazione del contratto. Ha valore di prova legale con una data certa
    event ContractCreated(address indexed user, address contractAddress);

    // Modificatore che riserva alla CER la facoltà di stipulare nuovi contratti.
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner");
        _;
    }

    constructor() {
        owner = msg.sender;
    }

    // Funzione che rappresenta il momento della stipula del contratto, il parametro user è uno pseudonimo
    // Per la legge questo non soddisfa il requisito "previa identificazione informatica delle parti"
    // il contratto rischia di non avere il valore di forma scritta
    function createContract(address user) external onlyOwner returns (address) {
        require(userContracts[user] == address(0), "Already exists");
        EnergyContract community = new EnergyContract(owner, user);
        userContracts[user] = address(community);
        emit ContractCreated(user, address(community));
        return address(community);
    }

    // Funzione di consultazione che permette di verificare l'esistenza di un contratto per uno specifico utente
    // Garantisce la trasparenza e l'accessibilità delle informazioni contrattuali
    function getCommunity(address user) external view returns (address) {
        return userContracts[user];
    }
}