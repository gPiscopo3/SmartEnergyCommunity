package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing energy schedules and consumption
type SmartContract struct {
	contractapi.Contract
}

// TimeSlot represents a time slot with kWh limit and consumption
type TimeSlot struct {
	Slot        uint8  `json:"slot"`
	KwhLimit    uint64 `json:"kwhLimit"`
	KwhConsumed uint64 `json:"kwhConsumed"`
}

// Schedule represents a user's daily schedule
type Schedule struct {
	Date  string              `json:"date"`
	Slots map[string]TimeSlot `json:"slots"`
}

// ExtendedSchedule aggiunge anche il nome dell'utente al Schedule
type ExtendedSchedule struct {
	User  string              `json:"user"`
	Date  string              `json:"date"`
	Slots map[string]TimeSlot `json:"slots"`
}

// RegisterSchedule registers a new schedule for a user
func (s *SmartContract) RegisterSchedule(ctx contractapi.TransactionContextInterface, user string, date string, slotIndicesJSON string, kwhLimitsJSON string) error {
	// Parse slotIndices
	var slotIndices []uint8
	if err := json.Unmarshal([]byte(slotIndicesJSON), &slotIndices); err != nil {
		return fmt.Errorf("Failed to parse slotIndices: %v", err)
	}

	// Parse kwhLimits
	var kwhLimits []uint64
	if err := json.Unmarshal([]byte(kwhLimitsJSON), &kwhLimits); err != nil {
		return fmt.Errorf("Failed to parse kwhLimits: %v", err)
	}

	// Validate inputs
	if err := s.validateInputs(user, date, slotIndices, kwhLimits); err != nil {
		return err
	}

	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return err
	}

	exists, err := s.ScheduleExists(ctx, user, date)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("Schedule already exists for user %s on date %s", user, date)
	}

	slots := make(map[string]TimeSlot)
	for i, slot := range slotIndices {
		ts := TimeSlot{
			Slot:        slot,
			KwhLimit:    kwhLimits[i],
			KwhConsumed: 0,
		}
		slots[fmt.Sprintf("%d", slot)] = ts
	}

	schedule := Schedule{
		Date:  date,
		Slots: slots,
	}

	scheduleBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}

	err = ctx.GetStub().PutState(scheduleKey, scheduleBytes)
	if err != nil {
		return err
	}

	ctx.GetStub().SetEvent("ScheduleRegistered", []byte(fmt.Sprintf("%s|%s", user, date)))
	return nil
}

// ReportConsumption reports energy consumption for a user, date, and slot
func (s *SmartContract) ReportConsumption(ctx contractapi.TransactionContextInterface, user string, date string, slot uint8, consumed uint64) error {
	if strings.TrimSpace(user) == "" {
		var err error
		user, err = s.GetSubmittingClientIdentity(ctx)
		if err != nil {
			return err
		}
	}

	// Input validation
	if strings.TrimSpace(date) == "" {
		return fmt.Errorf("Date cannot be empty")
	}
	if consumed == 0 {
		return fmt.Errorf("Consumed energy must be greater than 0")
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
		return fmt.Errorf("No schedule found for user %s on date %s", user, date)
	}

	var schedule Schedule
	err = json.Unmarshal(scheduleBytes, &schedule)
	if err != nil {
		return err
	}

	ts, ok := schedule.Slots[fmt.Sprintf("%d", slot)]
	if !ok {
		return fmt.Errorf("Slot %d not found in schedule", slot)
	}

	// Check for overflow
	if ts.KwhConsumed > ^uint64(0)-consumed {
		return fmt.Errorf("Consumption overflow detected")
	}

	ts.KwhConsumed += consumed
	schedule.Slots[fmt.Sprintf("%d", slot)] = ts

	updatedBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}

	err = ctx.GetStub().PutState(scheduleKey, updatedBytes)
	if err != nil {
		return err
	}

	ctx.GetStub().SetEvent("ConsumptionReported", []byte(fmt.Sprintf("%s|%s|%d|%d", user, date, slot, consumed)))

	if ts.KwhConsumed >= ts.KwhLimit {
		ctx.GetStub().SetEvent("PenaltyDetected", []byte(fmt.Sprintf("%s|%s|%d|%d|%d", user, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	}

	return nil
}

// GetSchedule retrieves a schedule for a user and date
func (s *SmartContract) GetSchedule(ctx contractapi.TransactionContextInterface, user string, date string) (*Schedule, error) {
	if strings.TrimSpace(user) == "" || strings.TrimSpace(date) == "" {
		return nil, fmt.Errorf("User and date cannot be empty")
	}

	scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return nil, err
	}

	scheduleBytes, err := ctx.GetStub().GetState(scheduleKey)
	if err != nil {
		return nil, err
	}
	if scheduleBytes == nil {
		return nil, fmt.Errorf("No schedule found for user %s on date %s", user, date)
	}

	var schedule Schedule
	err = json.Unmarshal(scheduleBytes, &schedule)
	if err != nil {
		return nil, err
	}

	return &schedule, nil
}

// GetAllSchedules returns all schedules, including the user who registered them
func (s *SmartContract) GetAllSchedules(ctx contractapi.TransactionContextInterface) ([]*ExtendedSchedule, error) {
	iterator, err := ctx.GetStub().GetStateByPartialCompositeKey("schedule", []string{})
	if err != nil {
		return nil, err
	}
	defer iterator.Close()

	var schedules []*ExtendedSchedule
	for iterator.HasNext() {
		result, err := iterator.Next()
		if err != nil {
			return nil, err
		}

		// Extract composite key attributes
		objectType, compositeKeyParts, err := ctx.GetStub().SplitCompositeKey(result.Key)
		if err != nil {
			return nil, err
		}
		if objectType != "schedule" || len(compositeKeyParts) != 2 {
			continue // skip if key structure is unexpected
		}
		user := compositeKeyParts[0]

		var schedule Schedule
		err = json.Unmarshal(result.Value, &schedule)
		if err != nil {
			return nil, err
		}

		extendedSchedule := &ExtendedSchedule{
			User:  user,
			Date:  schedule.Date,
			Slots: schedule.Slots,
		}
		schedules = append(schedules, extendedSchedule)
	}

	return schedules, nil
}

// QueryConsumption gets consumption for a specific slot
func (s *SmartContract) QueryConsumption(ctx contractapi.TransactionContextInterface, user string, date string, slot uint8) (*TimeSlot, error) {
	schedule, err := s.GetSchedule(ctx, user, date)
	if err != nil {
		return nil, err
	}

	ts, ok := schedule.Slots[fmt.Sprintf("%d", slot)]
	if !ok {
		return nil, fmt.Errorf("Slot %d not found in schedule", slot)
	}

	return &ts, nil
}

// ScheduleExists checks if a schedule exists for a user and date
func (s *SmartContract) ScheduleExists(ctx contractapi.TransactionContextInterface, user string, date string) (bool, error) {
	key, err := ctx.GetStub().CreateCompositeKey("schedule", []string{user, date})
	if err != nil {
		return false, err
	}
	bytes, err := ctx.GetStub().GetState(key)
	if err != nil {
		return false, err
	}
	return bytes != nil, nil
}

// GetSubmittingClientIdentity returns a simplified client identity
func (s *SmartContract) GetSubmittingClientIdentity(ctx contractapi.TransactionContextInterface) (string, error) {
	// Try to get MSPID first
	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return "", err
	}

	// Get client ID (certificate DN)
	id, err := ctx.GetClientIdentity().GetID()
	if err != nil {
		return "", err
	}

	// Extract CN (Common Name) from the DN
	parts := strings.Split(id, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, "CN=") {
			cn := strings.TrimPrefix(part, "CN=")
			return fmt.Sprintf("%s.%s", cn, mspID), nil
		}
	}

	// Fallback to full ID if CN not found
	return fmt.Sprintf("%s.%s", id, mspID), nil
}

// validateInputs performs input validation
func (s *SmartContract) validateInputs(user string, date string, slotIndices []uint8, kwhLimits []uint64) error {
	if strings.TrimSpace(user) == "" {
		return fmt.Errorf("User cannot be empty")
	}

	if strings.TrimSpace(date) == "" {
		return fmt.Errorf("Date cannot be empty")
	}

	// Validate date format (YYYY-MM-DD)
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fmt.Errorf("Invalid date format. Use YYYY-MM-DD")
	}

	if len(slotIndices) != len(kwhLimits) {
		return fmt.Errorf("Array mismatch: slotIndices and kwhLimits must have same length")
	}

	if len(slotIndices) == 0 {
		return fmt.Errorf("At least one time slot must be provided")
	}

	if len(slotIndices) > 24 {
		return fmt.Errorf("Maximum 24 time slots allowed")
	}

	// Validate slot indices (assuming 0-23 for 24-hour day)
	slotMap := make(map[uint8]bool)
	for _, slot := range slotIndices {
		if slot > 23 {
			return fmt.Errorf("Invalid slot index %d. Must be between 0-23", slot)
		}
		if slotMap[slot] {
			return fmt.Errorf("Duplicate slot index %d", slot)
		}
		slotMap[slot] = true
	}

	// Validate kWh limits
	for i, limit := range kwhLimits {
		if limit == 0 {
			return fmt.Errorf("kWh limit for slot %d must be greater than 0", slotIndices[i])
		}
	}

	return nil
}

// InitLedger initializes the ledger with sample users and schedules
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	// Sample users with their schedules (2 users, 1 day each, no consumption)
	sampleData := []struct {
		User        string
		Date        string
		SlotIndices []uint8
		KwhLimits   []uint64
	}{
		{
			User:        "alice",
			Date:        "2025-12-01",
			SlotIndices: []uint8{0, 1, 18, 19, 20, 21},
			KwhLimits:   []uint64{50, 30, 80, 100, 120, 90},
		},
		{
			User:        "bob",
			Date:        "2025-12-01",
			SlotIndices: []uint8{6, 7, 8, 18, 19, 20},
			KwhLimits:   []uint64{40, 35, 30, 90, 110, 85},
		},
	}

	// Initialize schedules for each user
	for _, data := range sampleData {
		// Check if schedule already exists
		exists, err := s.ScheduleExists(ctx, data.User, data.Date)
		if err != nil {
			return fmt.Errorf("Error checking schedule existence for %s on %s: %v", data.User, data.Date, err)
		}

		if exists {
			continue // Skip if already exists
		}

		// Create composite key
		scheduleKey, err := ctx.GetStub().CreateCompositeKey("schedule", []string{data.User, data.Date})
		if err != nil {
			return fmt.Errorf("Error creating composite key for %s on %s: %v", data.User, data.Date, err)
		}

		// Create slots map
		slots := make(map[string]TimeSlot)
		for i, slot := range data.SlotIndices {
			ts := TimeSlot{
				Slot:        slot,
				KwhLimit:    data.KwhLimits[i],
				KwhConsumed: 0, // No consumption initially
			}
			slots[fmt.Sprintf("%d", slot)] = ts
		}

		// Create schedule
		schedule := Schedule{
			Date:  data.Date,
			Slots: slots,
		}

		// Marshal and store
		scheduleBytes, err := json.Marshal(schedule)
		if err != nil {
			return fmt.Errorf("Error marshaling schedule for %s on %s: %v", data.User, data.Date, err)
		}

		err = ctx.GetStub().PutState(scheduleKey, scheduleBytes)
		if err != nil {
			return fmt.Errorf("Error storing schedule for %s on %s: %v", data.User, data.Date, err)
		}

		// Emit event
		ctx.GetStub().SetEvent("ScheduleRegistered", []byte(fmt.Sprintf("%s|%s", data.User, data.Date)))
	}

	// Emit initialization complete event
	ctx.GetStub().SetEvent("LedgerInitialized", []byte(fmt.Sprintf("Initialized with %d schedules", len(sampleData))))

	return nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		panic(fmt.Sprintf("Error creating energy chaincode: %v", err))
	}
	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Error starting energy chaincode: %v", err))
	}
}
