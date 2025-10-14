package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// L'intero "SmartContract" è l'infrastruttura legale che esegue e gestisce
// i singoli rapporti contratturali tra la CER e l'utente finale.
type SmartContract struct {
	contractapi.Contract
}

// TimeSlot e Schedule definiscono l'oggetto del contratto, specificano le prestazioni
// in modo deterministico e misurabile.
type TimeSlot struct {
	KwhLimit    uint64 `json:"kwhLimit"`
	KwhConsumed uint64 `json:"kwhConsumed"`
}

type Schedule struct {
	Date   uint32             `json:"date"`
	Slots  map[uint8]TimeSlot `json:"slots"`
	Exists bool               `json:"exists"`
}

// Contract rappresenta l'accordo tra le parti, la sua creazione segna il momento in
// cui il contratto si perfeziona.
type Contract struct {
	UserID     string `json:"userID"`
	OwnerID    string `json:"ownerID"`
	ContractID string `json:"contractID"`
	IsActive   bool   `json:"isActive"`
}

// Gestione della proprietà del contratto
const ownerKey = "contract_owner"

// Inizializza il ledger con il proprietraio del contratto, identificando una delle parti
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

// Meccansimo di controllo che assciura che solo la parte autorizzata possa
// modificare i termini del rapporto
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

// Permette di trasferire la proprietà del contratto ad un altro soggetto, legalmente
// equivale a una cessione del contratto
func (s *SmartContract) TransferOwnership(ctx contractapi.TransactionContextInterface, newOwner string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(newOwner) == "" {
		return fmt.Errorf("new owner cannot be empty")
	}
	return ctx.GetStub().PutState(ownerKey, []byte(newOwner))
}

// Fromazione del contratto, crea il vincolo giuridico tra la CER e l'utente finale.
// Soddisfa il requisito della forma scritta, necessaria per la normativa a condizione che
// le identità siano state verificate.
func (s *SmartContract) CreateContract(ctx contractapi.TransactionContextInterface, userID string) error {
	ownerBytes, err := ctx.GetStub().GetState(ownerKey)
	ownerID := string(ownerBytes)

	if err != nil {
		return err
	}

	contractID := fmt.Sprintf("%s_%s", "contract", userID)

	contractKey := s.getContractKey(contractID)
	existingContract, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return err
	}
	if existingContract != nil {
		return fmt.Errorf("contract already exists for user %s with contractID %s", userID, contractID)
	}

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

	// Scrittura sul registro, è l'atto che rende il contratto immutabile
	if err := ctx.GetStub().PutState(contractKey, contractBytes); err != nil {
		return err
	}

	// Evento che attesta l'avvenuta creazione del contratto
	eventPayload := fmt.Sprintf("%s|%s|%s|%t", contractID, userID, ownerID, contract.IsActive)
	ctx.GetStub().SetEvent("ContractCreated", []byte(eventPayload))
	return nil
}

// Permette alla CER di definire il limite di consumo, si tratta dell'imposizione
// di un vincolo contrattuale che l'utente finale si impegna a rispettare.
func (s *SmartContract) RegisterSchedule(ctx contractapi.TransactionContextInterface, user string, date uint32, slotIndicesJSON string, kwhLimitsJSON string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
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

	if date < 10000101 || date > 99991231 {
		return fmt.Errorf("invalid date format. Use YYYYMMDD as uint32")
	}

	var slotIndices []uint8
	if err := json.Unmarshal([]byte(slotIndicesJSON), &slotIndices); err != nil {
		return fmt.Errorf("failed to parse slotIndices: %v", err)
	}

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

	// Scrittura sul registro, l'evento associato ha valore di prova certa
	if err := ctx.GetStub().PutState(scheduleKey, scheduleBytes); err != nil {
		return err
	}
	ctx.GetStub().SetEvent("ScheduleRegistered", []byte(fmt.Sprintf("%s|%s|%d", contractID, user, date)))
	return nil
}

// Questa è la funzione di adempimento del contratto, l'utente dichiara i suoi consumi
// Questo è un atto giuridicamente rilevante che indice sull'esecuzione del contratto
func (s *SmartContract) ReportConsumption(ctx contractapi.TransactionContextInterface, date uint32, slot uint8, consumed uint64) error {
	user, err := s.GetSubmittingClientIdentity(ctx)
	if err != nil {
		return err
	}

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
	if ts.KwhConsumed > ^uint64(0)-consumed {
		return fmt.Errorf("consumption overflow detected")

	}
	ts.KwhConsumed += consumed
	schedule.Slots[slot] = ts
	updatedBytes, err := json.Marshal(schedule)
	if err != nil {
		return err
	}

	// Aggiornamento dello stato, prova dell'avvenuta esecuzione
	if err := ctx.GetStub().PutState(scheduleKey, updatedBytes); err != nil {
		return err
	}

	// Questo è il vincolo automatico definito dalla legge, al verificarsi della condizione
	// scatta un effetto predefinito che può essere assimilato a una clausola penale
	if ts.KwhConsumed > ts.KwhLimit {
		ctx.GetStub().SetEvent("PenaltyDetected", []byte(fmt.Sprintf("%s|%s|%d|%d|%d|%d", contractID, user, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	} else {
		ctx.GetStub().SetEvent("ConsumptionReported", []byte(fmt.Sprintf("%s|%s|%d|%d|%d|%d", contractID, user, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	}

	return nil
}

// Permette alla CER di modificare una condizione contrattuale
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

// Permette alla CER di eliminare un programma, ad esempio in caso di cessazione del contratto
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

// Permette alla CER di eliminare un contratto, ad esempio in caso di recesso o risoluzione
func (s *SmartContract) DeleteContract(ctx contractapi.TransactionContextInterface, contractID string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}

	contractKey := s.getContractKey(contractID)
	contractBytes, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return err
	}
	if contractBytes == nil {
		return fmt.Errorf("contract %s does not exist", contractID)
	}

	if err := ctx.GetStub().DelState(contractKey); err != nil {
		return err
	}

	ctx.GetStub().SetEvent("ContractDeleted", []byte(contractID))
	return nil
}

// GetSlotInfo e GetContract sono funzioni di sola lettura che non modificano lo stato
// garantiscono trasparenza e permettono alle parti di ispezionare lo stato del contratto in
// qualsiasi momento, fornendo una prova certa e immutabile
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

// Recupera l'identità certificata del chiamante della rete, si tratta della funzione che
// consente in parte la validità legale in quanto se legato a un processo robusto
// può soddisfare il requisito di legge della "identificazione informatica delle parti"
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
