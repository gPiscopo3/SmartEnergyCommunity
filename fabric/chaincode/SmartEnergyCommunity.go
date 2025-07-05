package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract implements the SimpleEnergyCommunity logic
type SmartContract struct {
	contractapi.Contract
}

// TimeSlot structure
type TimeSlot struct {
	KwhLimit    uint64 `json:"kwhLimit"`
	KwhConsumed uint64 `json:"kwhConsumed"`
}

// Schedule structure
type Schedule struct {
	Date        string             `json:"date"`
	Slots       map[uint8]TimeSlot `json:"slots"`
	SlotIndices []uint8            `json:"slotIndices"`
	Exists      bool               `json:"exists"`
}

// Ownership management
const ownerKey = "contract_owner"

// ========== Ownership ==========

func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	owner, err := s.GetSubmittingClientIdentity(ctx)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(ownerKey, []byte(owner)); err != nil {
		return err
	}
	return nil
}

func (s *SmartContract) onlyOwner(ctx contractapi.TransactionContextInterface) error {
	ownerBytes, err := ctx.GetStub().GetState(ownerKey)
	if err != nil {
		return err
	}
	caller, err := s.GetSubmittingClientIdentity(ctx)
	if err != nil {
		return err
	}
	if string(ownerBytes) != caller {
		return fmt.Errorf("only owner can perform this operation")
	}
	return nil
}

func (s *SmartContract) TransferOwnership(ctx contractapi.TransactionContextInterface, newOwner string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(newOwner) == "" {
		return fmt.Errorf("new owner cannot be empty")
	}
	return ctx.GetStub().PutState(ownerKey, []byte(newOwner))
}

// ========== Schedule Management ==========

// RegisterSchedule: only owner
func (s *SmartContract) RegisterSchedule(ctx contractapi.TransactionContextInterface, user string, date string, slotIndicesJSON string, kwhLimitsJSON string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	// Parse slotIndices
	var slotIndices []uint8
	if err := json.Unmarshal([]byte(slotIndicesJSON), &slotIndices); err != nil {
		return fmt.Errorf("failed to parse slotIndices: %v", err)
	}
	// Parse kwhLimits
	var kwhLimits []uint64
	if err := json.Unmarshal([]byte(kwhLimitsJSON), &kwhLimits); err != nil {
		return fmt.Errorf("failed to parse kwhLimits: %v", err)
	}
	if len(slotIndices) != len(kwhLimits) {
		return fmt.Errorf("array mismatch: slotIndices and kwhLimits must have same length")
	}
	if len(slotIndices) == 0 {
		return fmt.Errorf("at least one time slot must be provided")
	}
	// Validate date
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fmt.Errorf("invalid date format. Use YYYY-MM-DD")
	}
	// Key
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return err
	}
	exists, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return err
	}
	if exists != nil {
		return fmt.Errorf("schedule already exists")
	}
	// Build slots
	slots := make(map[uint8]TimeSlot)
	for i, slot := range slotIndices {
		slots[slot] = TimeSlot{
			KwhLimit:    kwhLimits[i],
			KwhConsumed: 0,
		}
	}
	schedule := Schedule{
		Date:        date,
		Slots:       slots,
		SlotIndices: slotIndices,
		Exists:      true,
	}
	scheduleBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(scheduleKey, scheduleBytes); err != nil {
		return err
	}
	ctx.GetStub().SetEvent("ScheduleRegistered", []byte(fmt.Sprintf("%s|%s", user, date)))
	return nil
}

// ReportConsumption: only user
func (s *SmartContract) ReportConsumption(ctx contractapi.TransactionContextInterface, date string, slot uint8, consumed uint64) error {
	user, err := s.GetSubmittingClientIdentity(ctx)

	if err != nil {
		return err
	}
	if consumed == 0 {
		return fmt.Errorf("consumed energy must be greater than 0")
	}
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return err
	}
	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return err
	}
	if scheduleBytes == nil {
		return fmt.Errorf("no schedule found for user %s", user)
	}
	var schedule Schedule
	if err := json.Unmarshal(scheduleBytes, &schedule); err != nil {
		return err
	}
	ts, ok := schedule.Slots[slot]
	if !ok {
		return fmt.Errorf("slot %d not found", slot)
	}
	// Overflow check
	if ts.KwhConsumed > ^uint64(0)-consumed {
		return fmt.Errorf("consumption overflow detected")
	}
	ts.KwhConsumed += consumed
	schedule.Slots[slot] = ts
	updatedBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(scheduleKey, updatedBytes); err != nil {
		return err
	}
	ctx.GetStub().SetEvent("ConsumptionReported", []byte(fmt.Sprintf("%s|%s|%d|%d", user, date, slot, consumed)))
	if ts.KwhConsumed > ts.KwhLimit {
		ctx.GetStub().SetEvent("PenaltyDetected", []byte(fmt.Sprintf("%s|%s|%d|%d|%d", user, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	}
	return nil
}

// UpdateSlotLimit: only owner
func (s *SmartContract) UpdateSlotLimit(ctx contractapi.TransactionContextInterface, user string, date string, slot uint8, newLimit uint64) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return err
	}
	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return err
	}
	if scheduleBytes == nil {
		return fmt.Errorf("no schedule found")
	}
	var schedule Schedule
	if err := json.Unmarshal(scheduleBytes, &schedule); err != nil {
		return err
	}
	ts, ok := schedule.Slots[slot]
	if !ok {
		return fmt.Errorf("slot %d not found", slot)
	}
	ts.KwhLimit = newLimit
	schedule.Slots[slot] = ts
	updatedBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(scheduleKey, updatedBytes); err != nil {
		return err
	}
	ctx.GetStub().SetEvent("ScheduleUpdated", []byte(fmt.Sprintf("%s|%s|%d|%d", user, date, slot, newLimit)))
	return nil
}

// DeleteSchedule: only owner
func (s *SmartContract) DeleteSchedule(ctx contractapi.TransactionContextInterface, user string, date string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return err
	}
	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return err
	}
	if scheduleBytes == nil {
		return fmt.Errorf("no schedule found")
	}
	if err := ctx.GetStub().DelState(scheduleKey); err != nil {
		return err
	}
	ctx.GetStub().SetEvent("ScheduleDeleted", []byte(fmt.Sprintf("%s|%s", user, date)))
	return nil
}

// ========== Query Functions ==========

// GetSlotInfo
func (s *SmartContract) GetSlotInfo(ctx contractapi.TransactionContextInterface, user string, date string, slot uint8) (*TimeSlot, error) {
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return nil, err
	}
	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return nil, err
	}
	if scheduleBytes == nil {
		return nil, fmt.Errorf("no schedule found")
	}
	var schedule Schedule
	if err := json.Unmarshal(scheduleBytes, &schedule); err != nil {
		return nil, err
	}
	ts, ok := schedule.Slots[slot]
	if !ok {
		return nil, fmt.Errorf("slot %d not found", slot)
	}
	return &ts, nil
}

// GetUserSlots
func (s *SmartContract) GetUserSlots(ctx contractapi.TransactionContextInterface, user string, date string) ([]uint8, error) {
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return nil, err
	}
	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return nil, err
	}
	if scheduleBytes == nil {
		return nil, fmt.Errorf("no schedule found")
	}
	var schedule Schedule
	if err := json.Unmarshal(scheduleBytes, &schedule); err != nil {
		return nil, err
	}
	return schedule.SlotIndices, nil
}

// GetAllScheduling
func (s *SmartContract) GetAllScheduling(ctx contractapi.TransactionContextInterface, user string, date string) (map[string]interface{}, error) {
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return nil, err
	}
	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return nil, err
	}
	if scheduleBytes == nil {
		return nil, fmt.Errorf("no schedule found")
	}
	var schedule Schedule
	if err := json.Unmarshal(scheduleBytes, &schedule); err != nil {
		return nil, err
	}
	limits := make([]uint64, len(schedule.SlotIndices))
	consumeds := make([]uint64, len(schedule.SlotIndices))
	for i, slot := range schedule.SlotIndices {
		ts := schedule.Slots[slot]
		limits[i] = ts.KwhLimit
		consumeds[i] = ts.KwhConsumed
	}
	return map[string]interface{}{
		"slots":        schedule.SlotIndices,
		"kwhLimits":    limits,
		"kwhConsumeds": consumeds,
	}, nil
}

// ========== Utility ==========

func (s *SmartContract) GetSubmittingClientIdentity(ctx contractapi.TransactionContextInterface) (string, error) {
	id, err := ctx.GetClientIdentity().GetID()
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *SmartContract) GetSubmittingClientIdentityPublic(ctx contractapi.TransactionContextInterface) (string, error) {
	return s.GetSubmittingClientIdentity(ctx)
}

func main() {
	chaincode, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		panic(fmt.Sprintf("Error creating chaincode: %v", err))
	}
	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Error starting chaincode: %v", err))
	}
}
