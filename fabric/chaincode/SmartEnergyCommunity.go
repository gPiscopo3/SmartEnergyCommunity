package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract implements the SimpleEnergyCommunity logic
// Questo è il contratto principale che gestisce la community energetica
type SmartContract struct {
	contractapi.Contract
}

// ========== Strutture Dati ==========

// TimeSlot structure
// Rappresenta una fascia oraria con il suo limite di consumo e il consumo effettivo
type TimeSlot struct {
	KwhLimit    uint64 `json:"kwhLimit"`    // Limite massimo di energia in kWh per questa fascia
	KwhConsumed uint64 `json:"kwhConsumed"` // Energia effettivamente consumata in kWh
}

// Schedule structure
// Rappresenta la pianificazione energetica per una specifica data
type Schedule struct {
	Date   uint32             `json:"date"`   // Data in formato YYYYMMDD (es. 20251007 per 7 ottobre 2025)
	Slots  map[uint8]TimeSlot `json:"slots"`  // Mappa delle fasce orarie con relativi limiti e consumi
	Exists bool               `json:"exists"` // Flag che indica se la schedulazione esiste
}

// UserContract structure to represent a virtual contract for a single user
// Implementa il pattern Factory per creare un "contratto virtuale" per ogni utente
type UserContract struct {
	ContractID string              `json:"contractId"` // Identificatore univoco del contratto
	UserID     string              `json:"userId"`     // Identificativo dell'utente
	Schedules  map[uint32]Schedule `json:"schedules"`  // Mappa delle schedulazioni, chiave = data come intero YYYYMMDD
	Active     bool                `json:"active"`     // Indica se il contratto è attivo
	CreatedAt  string              `json:"createdAt"`  // Timestamp di creazione del contratto
}

// ========== Costanti ==========

// Ownership management
const ownerKey = "contract_owner"                 // Chiave per memorizzare il proprietario del contratto
const contractRegistryKey = "user_contracts_registry" // Registro dei contratti utente

// ========== Gestione della Proprietà (Ownership) ==========

// InitLedger inizializza il ledger e imposta il proprietario del contratto
// Deve essere chiamata durante l'inizializzazione del chaincode
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	// Ottiene l'identità del chiamante e lo imposta come proprietario
	owner, err := s.GetSubmittingClientIdentity(ctx)
	if err != nil {
		return err
	}
	if err := ctx.GetStub().PutState(ownerKey, []byte(owner)); err != nil {
		return err
	}
	return nil
}

// onlyOwner verifica che il chiamante sia il proprietario del contratto
// Questa funzione implementa un controllo di autorizzazione per operazioni privilegiate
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

// TransferOwnership trasferisce la proprietà del contratto a un nuovo proprietario
// Solo il proprietario attuale può eseguire questa operazione
func (s *SmartContract) TransferOwnership(ctx contractapi.TransactionContextInterface, newOwner string) error {
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}
	if strings.TrimSpace(newOwner) == "" {
		return fmt.Errorf("new owner cannot be empty")
	}
	return ctx.GetStub().PutState(ownerKey, []byte(newOwner))
}

// ========== Implementazione del Pattern Factory ==========

// ContractRegistry tiene traccia di tutti i contratti utente creati
// Implementa un registro centralizzato per gestire i contratti virtuali
type ContractRegistry struct {
	Contracts map[string]string `json:"contracts"` // Mappa degli ID utente ai ID contratto
}

// Aggiunta di una costante per il registro degli ID contratto
const contractIDMapKey = "contract_id_map"

// GenerateContractID genera un ID contratto univoco basato sull'ID utente e timestamp
func (s *SmartContract) GenerateContractID(userId string) string {
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("contract_%s_%d", userId, timestamp)
}

// CreateUserContract crea un nuovo contratto virtuale per un utente specifico
// Questa funzione implementa il pattern Factory creando un contratto dedicato per ogni utente
func (s *SmartContract) CreateUserContract(ctx contractapi.TransactionContextInterface, userId string) error {
	// Verifica che il chiamante sia il proprietario
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}

	if strings.TrimSpace(userId) == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	// Verifica che il contratto non esista già
	contractKey := fmt.Sprintf("contract_%s", userId)
	contractBytes, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return fmt.Errorf("failed to read contract state: %v", err)
	}

	if contractBytes != nil {
		return fmt.Errorf("contract for user %s already exists", userId)
	}
	
	// Genera un ID contratto univoco
	contractID := s.GenerateContractID(userId)

	// Crea un nuovo contratto utente con struttura vuota
	userContract := UserContract{
		ContractID: contractID,
		UserID:     userId,
		Schedules:  make(map[uint32]Schedule),
		Active:     true,
		CreatedAt:  time.Now().Format(time.RFC3339),
	}

	userContractBytes, err := json.Marshal(userContract)
	if err != nil {
		return fmt.Errorf("failed to marshal user contract: %v", err)
	}

	// Salva il contratto utilizzando l'ID utente come chiave
	err = ctx.GetStub().PutState(contractKey, userContractBytes)
	if err != nil {
		return fmt.Errorf("failed to create user contract: %v", err)
	}
	
	// Salva anche una mappatura diretta dall'ID contratto all'ID utente
	if err := ctx.GetStub().PutState(contractID, []byte(userId)); err != nil {
		return fmt.Errorf("failed to create contract ID mapping: %v", err)
	}

	// Aggiorna il registro dei contratti
	registryBytes, err := ctx.GetStub().GetState(contractRegistryKey)
	if err != nil {
		return fmt.Errorf("failed to get contract registry: %v", err)
	}

	var registry ContractRegistry
	if registryBytes == nil {
		// Se il registro non esiste, ne crea uno nuovo
		registry = ContractRegistry{
			Contracts: make(map[string]string),
		}
	} else {
		// Altrimenti carica quello esistente
		err = json.Unmarshal(registryBytes, &registry)
		if err != nil {
			return fmt.Errorf("failed to unmarshal registry: %v", err)
		}
	}

	// Aggiunge l'utente al registro con il relativo ID contratto
	registry.Contracts[userId] = contractID

	updatedRegistryBytes, err := json.Marshal(registry)
	if err != nil {
		return fmt.Errorf("failed to marshal registry: %v", err)
	}

	err = ctx.GetStub().PutState(contractRegistryKey, updatedRegistryBytes)
	if err != nil {
		return fmt.Errorf("failed to update contract registry: %v", err)
	}

	// Emette un evento di creazione contratto
	ctx.GetStub().SetEvent("UserContractCreated", []byte(fmt.Sprintf("%s|%s", userId, contractID)))
	return nil
}

// GetContractByID recupera un contratto tramite il suo ID univoco
func (s *SmartContract) GetContractByID(ctx contractapi.TransactionContextInterface, contractID string) (*UserContract, error) {
	// Verifica che l'ID contratto sia valido
	if strings.TrimSpace(contractID) == "" {
		return nil, fmt.Errorf("contract ID cannot be empty")
	}
	
	// Recupera l'ID utente associato al contratto
	userIDBytes, err := ctx.GetStub().GetState(contractID)
	if err != nil {
		return nil, fmt.Errorf("failed to read user ID: %v", err)
	}
	
	if userIDBytes == nil {
		return nil, fmt.Errorf("contract with ID %s does not exist", contractID)
	}
	
	// Utilizza l'ID utente per recuperare il contratto
	return s.GetUserContract(ctx, string(userIDBytes))
}

// ListUserContracts elenca tutti i contratti utente registrati
// Utile per l'amministrazione e il monitoraggio della community
func (s *SmartContract) ListUserContracts(ctx contractapi.TransactionContextInterface) (map[string]string, error) {
	// Solo il proprietario può listare i contratti
	if err := s.onlyOwner(ctx); err != nil {
		return nil, err
	}

	// Legge il registro dei contratti
	registryBytes, err := ctx.GetStub().GetState(contractRegistryKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get contract registry: %v", err)
	}

	// Se il registro non esiste, restituisce una mappa vuota
	if registryBytes == nil {
		return make(map[string]string), nil
	}

	var registry ContractRegistry
	err = json.Unmarshal(registryBytes, &registry)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal registry: %v", err)
	}

	// Restituisce la mappa di utenti e ID contratto
	return registry.Contracts, nil
}

// GetUserContract recupera il contratto virtuale di un utente
// Utilizzata internamente da molte funzioni per accedere ai dati del contratto
func (s *SmartContract) GetUserContract(ctx contractapi.TransactionContextInterface, userId string) (*UserContract, error) {
	contractKey := fmt.Sprintf("contract_%s", userId)
	contractBytes, err := ctx.GetStub().GetState(contractKey)
	if err != nil {
		return nil, fmt.Errorf("failed to read contract state: %v", err)
	}

	if contractBytes == nil {
		return nil, fmt.Errorf("contract for user %s does not exist", userId)
	}

	var userContract UserContract
	err = json.Unmarshal(contractBytes, &userContract)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal user contract: %v", err)
	}

	// Verifica che il contratto sia attivo
	if !userContract.Active {
		return nil, fmt.Errorf("contract for user %s is not active", userId)
	}

	return &userContract, nil
}

// ========== Gestione delle Schedulazioni (Pattern Factory) ==========

// ValidateDate valida il formato della data come YYYYMMDD
// Verifica che la data sia in un formato valido e rappresenti una data reale
func (s *SmartContract) ValidateDate(date uint32) error {
	// Estrae anno, mese e giorno dalla data in formato YYYYMMDD
	year := int(date / 10000)
	month := int((date % 10000) / 100)
	day := int(date % 100)

	// Verifica che anno, mese e giorno siano in range validi
	if year < 2000 || year > 2100 {
		return fmt.Errorf("anno non valido: deve essere compreso tra 2000 e 2100")
	}
	if month < 1 || month > 12 {
		return fmt.Errorf("mese non valido: deve essere compreso tra 1 e 12")
	}

	// Verifica il numero di giorni nel mese
	var maxDays int
	switch month {
	case 4, 6, 9, 11:
		maxDays = 30
	case 2:
		// Calcolo anno bisestile
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			maxDays = 29
		} else {
			maxDays = 28
		}
	default:
		maxDays = 31
	}

	if day < 1 || day > maxDays {
		return fmt.Errorf("giorno non valido per il mese specificato")
	}

	return nil
}

// RegisterSchedule registra una nuova schedulazione per un utente specifico
// Permette di definire limiti di consumo energetico per diverse fasce orarie
func (s *SmartContract) RegisterSchedule(ctx contractapi.TransactionContextInterface, userId string, date uint32, slotIndicesJSON string, kwhLimitsJSON string) error {
	// Solo il proprietario può registrare schedulazioni
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}

	// Converte gli array JSON in oggetti Go
	var slotIndices []uint8
	if err := json.Unmarshal([]byte(slotIndicesJSON), &slotIndices); err != nil {
		return fmt.Errorf("failed to parse slotIndices: %v", err)
	}

	var kwhLimits []uint64
	if err := json.Unmarshal([]byte(kwhLimitsJSON), &kwhLimits); err != nil {
		return fmt.Errorf("failed to parse kwhLimits: %v", err)
	}

	// Verifica la validità dei parametri
	if len(slotIndices) != len(kwhLimits) {
		return fmt.Errorf("array mismatch: slotIndices and kwhLimits must have same length")
	}

	if len(slotIndices) == 0 {
		return fmt.Errorf("at least one time slot must be provided")
	}

	// Valida il formato della data (YYYYMMDD)
	if err := s.ValidateDate(date); err != nil {
		return fmt.Errorf("invalid date format: %v", err)
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, userId)
	if err != nil {
		return err
	}

	// Verifica che non esista già una schedulazione per quella data
	if _, exists := userContract.Schedules[date]; exists {
		return fmt.Errorf("schedule already exists for date %d", date)
	}

	// Costruisce la mappa delle fasce orarie con relativi limiti
	slots := make(map[uint8]TimeSlot)
	for i, slot := range slotIndices {
		slots[slot] = TimeSlot{
			KwhLimit:    kwhLimits[i],
			KwhConsumed: 0,
		}
	}

	// Crea la nuova schedulazione
	schedule := Schedule{
		Date:   date,
		Slots:  slots,
		Exists: true,
	}

	// Aggiorna il contratto utente
	userContract.Schedules[date] = schedule

	// Salva le modifiche
	contractKey := fmt.Sprintf("contract_%s", userId)
	updatedBytes, err := json.Marshal(userContract)
	if err != nil {
		return fmt.Errorf("failed to marshal user contract: %v", err)
	}

	if err := ctx.GetStub().PutState(contractKey, updatedBytes); err != nil {
		return err
	}

	// Emette un evento di registrazione schedulazione
	ctx.GetStub().SetEvent("ScheduleRegistered", []byte(fmt.Sprintf("%s|%d", userId, date)))
	return nil
}

// ReportConsumption registra il consumo energetico di un utente
// Può essere chiamata solo dall'utente proprietario del contratto
func (s *SmartContract) ReportConsumption(ctx contractapi.TransactionContextInterface, date uint32, slot uint8, consumed uint64) error {
	// Ottiene l'identità del chiamante (deve essere l'utente stesso)
	caller, err := s.GetSubmittingClientIdentity(ctx)
	if err != nil {
		return err
	}

	// Valida il formato della data
	if err := s.ValidateDate(date); err != nil {
		return fmt.Errorf("invalid date format: %v", err)
	}

	// Verifica che il consumo sia maggiore di zero
	if consumed == 0 {
		return fmt.Errorf("consumed energy must be greater than 0")
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, caller)
	if err != nil {
		return err
	}

	// Verifica che esista una schedulazione per quella data
	schedule, exists := userContract.Schedules[date]
	if !exists {
		return fmt.Errorf("no schedule found for date %d", date)
	}

	// Verifica che esista la fascia oraria specificata
	ts, ok := schedule.Slots[slot]
	if !ok {
		return fmt.Errorf("slot %d not found", slot)
	}

	// Verifica che non ci siano overflow aritmetici
	if ts.KwhConsumed > ^uint64(0)-consumed {
		return fmt.Errorf("consumption overflow detected")
	}

	// Aggiorna il consumo
	ts.KwhConsumed += consumed
	schedule.Slots[slot] = ts
	userContract.Schedules[date] = schedule

	// Salva le modifiche
	contractKey := fmt.Sprintf("contract_%s", caller)
	updatedBytes, err := json.Marshal(userContract)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(contractKey, updatedBytes); err != nil {
		return err
	}

	// Verifica se c'è una penalità per superamento del limite
	penalty := ""
	if ts.KwhConsumed > ts.KwhLimit {
		// Emetti un evento specifico di penalità
		ctx.GetStub().SetEvent("PenaltyDetected", []byte(fmt.Sprintf("%s|%d|%d|%d|%d", caller, date, slot, ts.KwhLimit, ts.KwhConsumed)))
	}

	// Emette un evento di consumo
	ctx.GetStub().SetEvent("ConsumptionReported", []byte(fmt.Sprintf("%s|%d|%d|%d%s", caller, date, slot, consumed, penalty)))
	return nil
}

// UpdateSlotLimit aggiorna il limite di consumo per una fascia oraria
// Solo il proprietario può modificare i limiti
func (s *SmartContract) UpdateSlotLimit(ctx contractapi.TransactionContextInterface, userId string, date uint32, slot uint8, newLimit uint64) error {
	// Solo il proprietario può aggiornare i limiti
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}

	// Valida il formato della data
	if err := s.ValidateDate(date); err != nil {
		return fmt.Errorf("invalid date format: %v", err)
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, userId)
	if err != nil {
		return err
	}

	// Verifica che esista una schedulazione per quella data
	schedule, exists := userContract.Schedules[date]
	if !exists {
		return fmt.Errorf("no schedule found for date %d", date)
	}

	// Verifica che esista la fascia oraria specificata
	ts, ok := schedule.Slots[slot]
	if !ok {
		return fmt.Errorf("slot %d not found", slot)
	}

	// Aggiorna il limite
	ts.KwhLimit = newLimit
	schedule.Slots[slot] = ts
	userContract.Schedules[date] = schedule

	// Salva le modifiche
	contractKey := fmt.Sprintf("contract_%s", userId)
	updatedBytes, err := json.Marshal(userContract)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(contractKey, updatedBytes); err != nil {
		return err
	}

	// Emette un evento di aggiornamento schedulazione
	ctx.GetStub().SetEvent("ScheduleUpdated", []byte(fmt.Sprintf("%s|%d|%d|%d", userId, date, slot, newLimit)))
	return nil
}

// DeleteSchedule elimina una schedulazione esistente
// Solo il proprietario può eliminare schedulazioni
func (s *SmartContract) DeleteSchedule(ctx contractapi.TransactionContextInterface, userId string, date uint32) error {
	// Solo il proprietario può eliminare schedulazioni
	if err := s.onlyOwner(ctx); err != nil {
		return err
	}

	// Valida il formato della data
	if err := s.ValidateDate(date); err != nil {
		return fmt.Errorf("invalid date format: %v", err)
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, userId)
	if err != nil {
		return err
	}

	// Verifica che esista una schedulazione per quella data
	if _, exists := userContract.Schedules[date]; !exists {
		return fmt.Errorf("no schedule found for date %d", date)
	}

	// Elimina la schedulazione
	delete(userContract.Schedules, date)

	// Salva le modifiche
	contractKey := fmt.Sprintf("contract_%s", userId)
	updatedBytes, err := json.Marshal(userContract)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(contractKey, updatedBytes); err != nil {
		return err
	}

	// Emette un evento di eliminazione schedulazione
	ctx.GetStub().SetEvent("ScheduleDeleted", []byte(fmt.Sprintf("%s|%d", userId, date)))
	return nil
}

// ========== Funzioni di Query ==========

// GetSlotInfo restituisce informazioni su una specifica fascia oraria
// Utile per verificare limiti e consumi
func (s *SmartContract) GetSlotInfo(ctx contractapi.TransactionContextInterface, userId string, date uint32, slot uint8) (*TimeSlot, error) {
	// Valida il formato della data
	if err := s.ValidateDate(date); err != nil {
		return nil, fmt.Errorf("invalid date format: %v", err)
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, userId)
	if err != nil {
		return nil, err
	}

	// Verifica che esista una schedulazione per quella data
	schedule, exists := userContract.Schedules[date]
	if !exists {
		return nil, fmt.Errorf("no schedule found for date %d", date)
	}

	// Verifica che esista la fascia oraria specificata
	ts, ok := schedule.Slots[slot]
	if !ok {
		return nil, fmt.Errorf("slot %d not found", slot)
	}

	return &ts, nil
}

// GetUserSlots restituisce le fasce orarie disponibili per un utente in una data specifica
// Ritorna gli indici delle fasce orarie presenti nella schedulazione
func (s *SmartContract) GetUserSlots(ctx contractapi.TransactionContextInterface, userId string, date uint32) ([]uint8, error) {
	// Valida il formato della data
	if err := s.ValidateDate(date); err != nil {
		return nil, fmt.Errorf("invalid date format: %v", err)
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, userId)
	if err != nil {
		return nil, err
	}

	// Verifica che esista una schedulazione per quella data
	schedule, exists := userContract.Schedules[date]
	if !exists {
		return nil, fmt.Errorf("no schedule found for date %d", date)
	}

	// Estrae gli indici delle fasce orarie dalla mappa
	slots := make([]uint8, 0, len(schedule.Slots))
	for slot := range schedule.Slots {
		slots = append(slots, slot)
	}

	return slots, nil
}

// GetAllScheduling restituisce tutte le informazioni di schedulazione per un utente in una data
// Fornisce un quadro completo di fasce orarie, limiti e consumi
func (s *SmartContract) GetAllScheduling(ctx contractapi.TransactionContextInterface, userId string, date uint32) (map[string]interface{}, error) {
	// Valida il formato della data
	if err := s.ValidateDate(date); err != nil {
		return nil, fmt.Errorf("invalid date format: %v", err)
	}

	// Recupera il contratto dell'utente
	userContract, err := s.GetUserContract(ctx, userId)
	if err != nil {
		return nil, err
	}

	// Verifica che esista una schedulazione per quella data
	schedule, exists := userContract.Schedules[date]
	if !exists {
		return nil, fmt.Errorf("no schedule found for date %d", date)
	}

	// Prepara gli array per la risposta
	slots := make([]uint8, 0, len(schedule.Slots))
	limits := make([]uint64, 0, len(schedule.Slots))
	consumeds := make([]uint64, 0, len(schedule.Slots))

	// Popola gli array con i dati delle fasce orarie
	for slot, ts := range schedule.Slots {
		slots = append(slots, slot)
		limits = append(limits, ts.KwhLimit)
		consumeds = append(consumeds, ts.KwhConsumed)
	}

	// Restituisce una mappa con tutti i dati
	return map[string]interface{}{
		"date":         date,
		"slots":        slots,
		"kwhLimits":    limits,
		"kwhConsumeds": consumeds,
	}, nil
}

// ========== Funzioni di Utilità ==========

// GetSubmittingClientIdentity estrae l'identità del chiamante dalla transazione
// Funzione interna usata per l'autenticazione
func (s *SmartContract) GetSubmittingClientIdentity(ctx contractapi.TransactionContextInterface) (string, error) {
	id, err := ctx.GetClientIdentity().GetID()
	if err != nil {
		return "", err
	}
	return id, nil
}

// GetSubmittingClientIdentityPublic è un wrapper pubblico per GetSubmittingClientIdentity
// Utile per verificare l'identità dell'utente nelle applicazioni client
func (s *SmartContract) GetSubmittingClientIdentityPublic(ctx contractapi.TransactionContextInterface) (string, error) {
	return s.GetSubmittingClientIdentity(ctx)
}

// Punto di ingresso principale del chaincode
func main() {
	// Crea e avvia il chaincode
	chaincode, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		panic(fmt.Sprintf("Error creating chaincode: %v", err))
	}
	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Error starting chaincode: %v", err))
	}
}