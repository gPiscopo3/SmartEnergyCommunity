// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

contract EnergyContract {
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

    address public owner;
    address public user;
    mapping(uint32 => Schedule) private schedules;

    event ScheduleRegistered(uint32 date, uint8[] slots);
    event ConsumptionReported(uint32 date, uint8 slot, uint256 consumed);
    event PenaltyDetected(uint32 date, uint8 slot, uint256 limit, uint256 consumed);
    event ScheduleDeleted(uint32 date);
    event ScheduleUpdated(uint32 date, uint8 slot, uint256 newLimit);

    modifier onlyOwner() {
        require(msg.sender == owner, "Only owner can perform this operation");
        _;
    }

    modifier onlyUser() {
        require(msg.sender == user, "Not authorized");
        _;
    }

    constructor(address _owner, address _user) {
        require(_owner != address(0), "Owner address is mandatory");
        require(_user != address(0), "User address is mandatory");
        owner = _owner;
        user = _user;
    }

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

        if (ts.kwhConsumed > ts.kwhLimit) {
            emit PenaltyDetected(date, slot, ts.kwhLimit, ts.kwhConsumed);
            // TO DO: penalità
        }
    }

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

    function deleteSchedule(uint32 date) external onlyOwner {
        Schedule storage schedule = schedules[date];
        require(schedule.exists, "No schedule found");

        delete schedules[date];

        emit ScheduleDeleted(date);
    }

    function transferOwnership(address newOwner) external onlyOwner {
        require(newOwner != address(0), "New owner cannot be zero address");
        owner = newOwner;
    }
}

