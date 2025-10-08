package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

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
	Date   uint32             `json:"date"` // YYYYMMDD
	Slots  map[uint8]TimeSlot `json:"slots"`
	Exists bool               `json:"exists"`
}

type Contract struct {
	UserID     string `json:"userID"`
	OwnerID    string `json:"ownerID"`
	ContractID string `json:"contractID"` // Unique contract identifier
	IsActive   bool   `json:"isActive"`   // Contract status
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

// CreateContract initializes a new contract between the user and the CER owner
func (s *SmartContract) CreateContract(ctx contractapi.TransactionContextInterface, userID string) error {
	ownerBytes, err := ctx.GetStub().GetState(ownerKey)
	ownerID := string(ownerBytes)

	if err != nil {
		return err
	}

	// Generate a unique contract ID
	contractID := fmt.Sprintf("%s_%s", "contract", userID)

	// Check if the contract already exists
	contractKey := s.getContractKey(contractID)
	existingContract, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return err
	}
	if existingContract != nil {
		return fmt.Errorf("contract already exists for user %s with contractID %s", userID, contractID)
	}

	// Create the contract
	contract := Contract{
		UserID:     userID,
		OwnerID:    ownerID,
		ContractID: contractID,
		IsActive:   true,
	}

	contractBytes, err := json.Marshal(contract)
	if err != nil {
		return err
	}

	// Save the contract to the ledger
	if err := ctx.GetStub().PutState(contractKey, contractBytes); err != nil {
		return err
	}

	// Include more info in the event: contractID, userID, ownerID, isActive
	eventPayload := fmt.Sprintf("%s|%s|%s|%t", contractID, userID, ownerID, contract.IsActive)
	ctx.GetStub().SetEvent("ContractCreated", []byte(eventPayload))
	return nil
}

// ========== Schedule Management ==========

// RegisterSchedule: only owner
func (s *SmartContract) RegisterSchedule(ctx contractapi.TransactionContextInterface, user string, date uint32, slotIndicesJSON string, kwhLimitsJSON string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	// Verifica che esista un contratto attivo per l'utente
	contractID := fmt.Sprintf("%s_%s", "contract", user)
	contractKey := s.getContractKey(contractID)
	contractBytes, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return err
	}
	if contractBytes == nil {
		return fmt.Errorf("no active contract for user %s", user)
	}
	var contract Contract
	if err := json.Unmarshal(contractBytes, &contract); err != nil {
		return err
	}
	if !contract.IsActive {
		return fmt.Errorf("contract for user %s is not active", user)
	}

	// Validate date format: must be YYYYMMDD
	if date < 10000101 || date > 99991231 {
		return fmt.Errorf("invalid date format. Use YYYYMMDD as uint32")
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

	// Key
	dateStr := strconv.FormatUint(uint64(date), 10)
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, dateStr})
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
		Date:   date,
		Slots:  slots,
		Exists: true,
	}
	scheduleBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(scheduleKey, scheduleBytes); err != nil {
		return err
	}
	ctx.GetStub().SetEvent("ScheduleRegistered", []byte(fmt.Sprintf("%s|%s|%d", contractID, user, date)))
	return nil
}

// ReportConsumption: only user
func (s *SmartContract) ReportConsumption(ctx contractapi.TransactionContextInterface, date uint32, slot uint8, consumed uint64) error {
	user, err := s.GetSubmittingClientIdentity(ctx)
	if err != nil {
		return err
	}

	// Verifica che esista un contratto attivo per l'utente
	contractID := fmt.Sprintf("%s_%s", "contract", user)
	contractKey := s.getContractKey(contractID)
	contractBytes, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return err
	}
	if contractBytes == nil {
		return fmt.Errorf("no active contract for user %s", user)
	}
	var contract Contract
	if err := json.Unmarshal(contractBytes, &contract); err != nil {
		return err
	}
	if !contract.IsActive {
		return fmt.Errorf("contract for user %s is not active", user)
	}

	if consumed == 0 {
		return fmt.Errorf("consumed energy must be greater than 0")
	}

	dateStr := strconv.FormatUint(uint64(date), 10)
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, dateStr})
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

	if ts.KwhConsumed > ts.KwhLimit {
		ctx.GetStub().SetEvent("PenaltyDetected", []byte(fmt.Sprintf("%s|%s|%d|%d|%d|%d", contractID, user, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	} else {
		ctx.GetStub().SetEvent("ConsumptionReported", []byte(fmt.Sprintf("%s|%s|%d|%d|%d|%d", contractID, user, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	}

	return nil
}

// UpdateSlotLimit: only owner
func (s *SmartContract) UpdateSlotLimit(ctx contractapi.TransactionContextInterface, user string, date uint32, slot uint8, newLimit uint64) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	dateStr := strconv.FormatUint(uint64(date), 10)
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, dateStr})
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
	ctx.GetStub().SetEvent("ScheduleUpdated", []byte(fmt.Sprintf("%s|%d|%d|%d", user, date, slot, newLimit)))
	return nil
}

// DeleteSchedule: only owner
func (s *SmartContract) DeleteSchedule(ctx contractapi.TransactionContextInterface, user string, date uint32) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	dateStr := strconv.FormatUint(uint64(date), 10)
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, dateStr})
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
	ctx.GetStub().SetEvent("ScheduleDeleted", []byte(fmt.Sprintf("%s|%d", user, date)))
	return nil
}

// ========== Query Functions ==========

// GetSlotInfo
func (s *SmartContract) GetSlotInfo(ctx contractapi.TransactionContextInterface, user string, date uint32, slot uint8) (*TimeSlot, error) {
	dateStr := strconv.FormatUint(uint64(date), 10)
	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, dateStr})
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

func (s *SmartContract) GetContract(ctx contractapi.TransactionContextInterface, contractID string) (*Contract, error) {
	contractKey := s.getContractKey(contractID)
	contractBytes, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return nil, err
	}
	if contractBytes == nil {
		return nil, fmt.Errorf("contract not found")
	}

	var contract Contract
	if err := json.Unmarshal(contractBytes, &contract); err != nil {
		return nil, err
	}

	return &contract, nil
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

func (s *SmartContract) getContractKey(contractID string) string {
	return fmt.Sprintf("contract_%s", contractID)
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
