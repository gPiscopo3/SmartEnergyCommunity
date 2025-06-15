// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

contract SimpleEnergyCommunity {

    /*
        Nota bene:
        - Rappresentiamo i kWh usando fixed-point arithmetic (moltiplicando per uno scaling factor, es. 1000).
    */

    struct TimeSlot {
        uint256 kwhLimit;       // Limite di kWh consentiti
        uint256 kwhConsumed;    // kWh consumati nello slot temporale
    }

    struct Schedule {
        uint32 date;                        // Data rappresentata come intero (es. YYYYMMDD o timestamp giornaliero)
        mapping(uint8 => TimeSlot) slots;   // Mapping degli slot temporali
        uint8[] slotIndices;                // Elenco degli slot popolati (per iterazione)
        bool exists;                        // Flag di esistenza dello scheduling
    }

    address public owner;
    mapping(address => mapping(uint32 => Schedule)) private schedules;

    // Eventi
    event ScheduleRegistered(address indexed user, uint32 date);
    event ConsumptionReported(address indexed user, uint32 date, uint8 slot, uint256 consumed);
    event PenaltyDetected(address indexed user, uint32 date, uint8 slot, uint256 limit, uint256 consumed);
    event ScheduleDeleted(address indexed user, uint32 date);
    event ScheduleUpdated(address indexed user, uint32 date, uint8 slot, uint256 newLimit);

    // Modificatori di autenticazione
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner can perform this operation");
        _;
    }

    modifier onlyUser(address user) {
        require(msg.sender == user, "Not authorized");
        _;
    }

    constructor() {
        owner = msg.sender;
    }

    // Funzione per registrare uno scheduling (solo scheduler)
    function registerSchedule(
        address user,
        uint32 date,
        uint8[] calldata slotIndex,
        uint256[] calldata kwhLimits
    ) external onlyOwner {

        require(slotIndex.length == kwhLimits.length, "Array mismatch");
        Schedule storage schedule = schedules[user][date];
        require(!schedule.exists, "Schedule already exists");

        schedule.date = date;
        schedule.exists = true;

        for (uint i = 0; i < slotIndex.length; i++) {
            uint8 slot = slotIndex[i];
            schedule.slots[slot] = TimeSlot({
                kwhLimit: kwhLimits[i],
                kwhConsumed: 0
            });
            schedule.slotIndices.push(slot);
        }

        emit ScheduleRegistered(user, date);
    }

    // Funzione per riportare i consumi (solo da parte dell'utente stesso)
    function reportConsumption(
        uint32 date,
        uint8 slot,
        uint256 consumed
    ) external {
        Schedule storage schedule = schedules[msg.sender][date];
        require(schedule.exists, "No schedule found");

        TimeSlot storage ts = schedule.slots[slot];
        ts.kwhConsumed += consumed;

        emit ConsumptionReported(msg.sender, date, slot, consumed);

        if (ts.kwhConsumed > ts.kwhLimit) {
            emit PenaltyDetected(msg.sender, date, slot, ts.kwhLimit, ts.kwhConsumed);
            // TO DO: definire una logica di penalità
        }
    }

    // Funzione per ottenere info su uno slot
    function getSlotInfo(
        address user,
        uint32 date,
        uint8 slot
    ) external view returns (uint256 kwhLimit, uint256 kwhConsumed) {
        Schedule storage schedule = schedules[user][date];
        require(schedule.exists, "No schedule found");

        TimeSlot storage ts = schedule.slots[slot];
        return (ts.kwhLimit, ts.kwhConsumed);
    }

    // Funzione per ottenere gli slot di un utente
    function getUserSlots(
        address user,
        uint32 date
    ) external view returns (uint8[] memory) {
        Schedule storage schedule = schedules[user][date];
        require(schedule.exists, "No schedule found");
        return schedule.slotIndices;
    }

    /// Permette di ottenere tutte le informazioni di uno scheduling
    function getAllScheduling(address user, uint32 date) external view returns (
        uint8[] memory slots,
        uint256[] memory kwhLimits,
        uint256[] memory kwhConsumeds
    ) {
        Schedule storage schedule = schedules[user][date];
        require(schedule.exists, "No schedule found");

        uint8[] memory slotIndices = schedule.slotIndices;
        uint256[] memory limits = new uint256[](slotIndices.length);
        uint256[] memory consumeds = new uint256[](slotIndices.length);

        for (uint i = 0; i < slotIndices.length; i++) {
            uint8 slot = slotIndices[i];
            TimeSlot storage ts = schedule.slots[slot];
            limits[i] = ts.kwhLimit;
            consumeds[i] = ts.kwhConsumed;
        }

        return (slotIndices, limits, consumeds);
    }

    // Funzione per aggiornare un limite (solo owner)
    function updateSlotLimit(
        address user,
        uint32 date,
        uint8 slot,
        uint256 newLimit
    ) external onlyOwner {
        Schedule storage schedule = schedules[user][date];
        require(schedule.exists, "No schedule found");
        schedule.slots[slot].kwhLimit = newLimit;

        emit ScheduleUpdated(user, date, slot, newLimit);
    }

    // Funzione per eliminare uno scheduling (solo owner)
    function deleteSchedule(address user, uint32 date) external onlyOwner {
        Schedule storage schedule = schedules[user][date];
        require(schedule.exists, "No schedule found");

        delete schedules[user][date];

        emit ScheduleDeleted(user, date);
    }

    // Funzione di emergenza per trasferire la proprietà
    function transferOwnership(address newOwner) external onlyOwner {
        require(newOwner != address(0), "New owner cannot be zero address");
        owner = newOwner;
    }

}

