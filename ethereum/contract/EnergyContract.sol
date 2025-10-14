// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

contract EnergyContract {

    // Questre strutture definiscono l'oggetto del contratto, descrivono le prestazioni
    // in modo determinstico, dunque limiti e consumi in kWh
    struct TimeSlot {
        uint256 kwhLimit;
        uint256 kwhConsumed;
        bool exists;
    }

    struct Schedule {
        uint32 date;
        mapping(uint8 => TimeSlot) slots;
        bool exists;
    }

    // Le parti del contratto, 'owner' è la CER, 'user' è l'utente finale
    // Entrambi sono indirizzi pseudonimi dunque non identificano una persona fisica
    // Per la legge italiana manca l'identificazione informatica delle parti per la validità come forma scritta
    address public owner;
    address public user;

    // Registro delle prestazioni contrattuali, mappa una data a una schedulazione
    mapping(uint32 => Schedule) private schedules;

    // Eventi che notificano le operazioni più rilevanti ai fini della prova legale
    // Hanno valore di prova, forniscono una data certa
    event ScheduleRegistered(uint32 date, uint8[] slots);
    event ConsumptionReported(uint32 date, uint8 slot, uint256 consumed);
    event PenaltyDetected(uint32 date, uint8 slot, uint256 limit, uint256 consumed);
    event ScheduleDeleted(uint32 date);
    event ScheduleUpdated(uint32 date, uint8 slot, uint256 newLimit);

    // Modificatori che definiscono i ruoli e i permessi delle parti
    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner can perform this operation");
        _;
    }

    modifier onlyUser() {
        require(msg.sender == user, "Not authorized");
        _;
    }

    // Il costruttore inizializza le parti del contratto
    constructor(address _owner, address _user) {
        require(_owner != address(0), "Owner address is mandatory");
        require(_user != address(0), "User address is mandatory");
        owner = _owner;
        user = _user;
    }

    // Questa funzione rappresenta la definizione delle prestazioni contrattuali da parte della CER
    // La logica che viene implementata è l'attuazione dell'accordo contrattuale
    function registerSchedule(
        uint32 date,
        uint8[] calldata slotIndex,
        uint256[] calldata kwhLimits
    ) external onlyOwner {
        require(slotIndex.length == kwhLimits.length, "Array mismatch");
        Schedule storage schedule = schedules[date];
        require(!schedule.exists, "Schedule already exists");

        schedule.date = date;
        schedule.exists = true;

        for (uint i = 0; i < slotIndex.length; i++) {
            uint8 slot = slotIndex[i];
            require(!schedule.slots[slot].exists, "Duplicate slot");
            schedule.slots[slot] = TimeSlot({
                kwhLimit: kwhLimits[i],
                kwhConsumed: 0,
                exists: true
            });
        }

        emit ScheduleRegistered(date, slotIndex);
    }

    // Questa funzione rappresenta l'adempimento di un'obbligazione contrattuale da parte dell'utente
    // La dichiarazione del consumo ha valore legale
    function reportConsumption(
        uint32 date,
        uint8 slot,
        uint256 consumed
    ) external onlyUser {
        Schedule storage schedule = schedules[date];
        require(schedule.exists, "No schedule found");
        require(schedule.slots[slot].exists, "Slot not found");

        TimeSlot storage ts = schedule.slots[slot];
        ts.kwhConsumed += consumed;

        emit ConsumptionReported(date, slot, consumed);

        // In questo punto si manifesta il "vincolo automatico" descritto dalla legge
        // Al verificarsi di una condizione scatta un effetto predefinto che in questo caso
        // è la segnalazione di una violazione contrattuale
        if (ts.kwhConsumed > ts.kwhLimit) {
            emit PenaltyDetected(date, slot, ts.kwhLimit, ts.kwhConsumed);
        }
    }

    // Entrambe le funzioni di "get" garantiscono la trasparenza e il diritto di accesso
    // delle parti ai termini e allo stato di esecuzione del contratto
    function getSlotInfo(
        uint32 date,
        uint8 slot
    ) external view returns (uint256 kwhLimit, uint256 kwhConsumed) {
        Schedule storage schedule = schedules[date];
        require(schedule.exists, "No schedule found");
        require(schedule.slots[slot].exists, "Slot not found");

        TimeSlot storage ts = schedule.slots[slot];
        return (ts.kwhLimit, ts.kwhConsumed);
    }

    function getAllScheduling(uint32 date, uint8[] calldata slotIndex) external view returns (
        uint8[] memory slots,
        uint256[] memory kwhLimits,
        uint256[] memory kwhConsumeds
    ) {
        Schedule storage schedule = schedules[date];
        require(schedule.exists, "No schedule found");

        uint256 len = slotIndex.length;
        uint256[] memory limits = new uint256[](len);
        uint256[] memory consumeds = new uint256[](len);

        for (uint i = 0; i < len; i++) {
            uint8 slot = slotIndex[i];
            require(schedule.slots[slot].exists, "Slot not found");
            TimeSlot storage ts = schedule.slots[slot];
            limits[i] = ts.kwhLimit;
            consumeds[i] = ts.kwhConsumed;
        }

        return (slotIndex, limits, consumeds);
    }

    // Questa funzione rappresente il diritto di modifica unilaterale del contratto. Per poter essere applicata
    // deve essere prevista nel contratto stesso. La modifica deve rispettare eventuali normative a 
    // tutela del consumatore
    function updateSlotLimit(
        uint32 date,
        uint8 slot,
        uint256 newLimit
    ) external onlyOwner {
        Schedule storage schedule = schedules[date];
        require(schedule.exists, "No schedule found");
        require(schedule.slots[slot].exists, "Slot not found");
        schedule.slots[slot].kwhLimit = newLimit;

        emit ScheduleUpdated(date, slot, newLimit);
    }

    // Questa funzione equivale alla risoluzione o alla cancellazione di una parte del contratto
    // Estingue gli effetti giuridici del contratto per la data specificata
    function deleteSchedule(uint32 date) external onlyOwner {
        Schedule storage schedule = schedules[date];
        require(schedule.exists, "No schedule found");

        delete schedules[date];

        emit ScheduleDeleted(date);
    }

    // Funzione di cessione del contratto dal lato del gestore
    function transferOwnership(address newOwner) external onlyOwner {
        require(newOwner != address(0), "New owner cannot be zero address");
        owner = newOwner;
    }
    
}

