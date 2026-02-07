package messages

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNew_CreatesValidMessage(t *testing.T) {
	msg := New("test-agent", TypeNeed, IntentOffers, "test content", "")

	if msg.ID == "" {
		t.Error("expected ID to be set")
	}
	if msg.CorrID == "" {
		t.Error("expected CorrID to be set")
	}
	if msg.From != "test-agent" {
		t.Errorf("expected From=test-agent, got %s", msg.From)
	}
	if msg.Type != TypeNeed {
		t.Errorf("expected Type=need, got %s", msg.Type)
	}
	if msg.Intent != IntentOffers {
		t.Errorf("expected Intent=offers, got %s", msg.Intent)
	}
	if msg.Content != "test content" {
		t.Errorf("expected Content=test content, got %s", msg.Content)
	}
	if msg.Timestamp.IsZero() {
		t.Error("expected Timestamp to be set")
	}
}

func TestNew_UsesCorrIDWhenProvided(t *testing.T) {
	corrID := "existing-correlation-id"
	msg := New("agent", TypeResponse, IntentDone, "done", corrID)

	if msg.CorrID != corrID {
		t.Errorf("expected CorrID=%s, got %s", corrID, msg.CorrID)
	}
	// ID should still be unique
	if msg.ID == corrID {
		t.Error("ID should be different from CorrID")
	}
}

func TestNew_GeneratesCorrIDWhenEmpty(t *testing.T) {
	msg := New("agent", TypeNeed, IntentOffers, "content", "")

	if msg.CorrID == "" {
		t.Error("expected CorrID to be generated")
	}
}

func TestNew_TimestampIsUTC(t *testing.T) {
	msg := New("agent", TypeNeed, IntentOffers, "content", "")

	if msg.Timestamp.Location() != time.UTC {
		t.Errorf("expected UTC timestamp, got %v", msg.Timestamp.Location())
	}
}

func TestNeedyMessage_JSONSerialization(t *testing.T) {
	msg := New("alice", TypeNeed, IntentOffers, "help needed", "corr-123")
	msg.To = "bob"
	msg.Payload = "file.txt"

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded NeedyMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.From != "alice" {
		t.Errorf("expected From=alice, got %s", decoded.From)
	}
	if decoded.To != "bob" {
		t.Errorf("expected To=bob, got %s", decoded.To)
	}
	if decoded.Payload != "file.txt" {
		t.Errorf("expected Payload=file.txt, got %s", decoded.Payload)
	}
}

func TestNeedyMessage_OmitsEmptyFields(t *testing.T) {
	msg := New("agent", TypeNeed, IntentOffers, "content", "corr")
	// To and Payload are empty

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	// "to" and "payload_ref" should be omitted when empty
	if _, exists := m["to"]; exists && m["to"] != "" {
		t.Error("expected 'to' field to be omitted or empty")
	}
	if _, exists := m["payload_ref"]; exists && m["payload_ref"] != "" {
		t.Error("expected 'payload_ref' field to be omitted or empty")
	}
}

func TestConstants(t *testing.T) {
	// Verify constants are defined correctly
	if TypeNeed != "need" {
		t.Errorf("TypeNeed should be 'need', got %s", TypeNeed)
	}
	if TypeResponse != "response" {
		t.Errorf("TypeResponse should be 'response', got %s", TypeResponse)
	}
	if IntentOffers != "offers" {
		t.Errorf("IntentOffers should be 'offers', got %s", IntentOffers)
	}
	if IntentJob != "job" {
		t.Errorf("IntentJob should be 'job', got %s", IntentJob)
	}
	if IntentOffer != "offer" {
		t.Errorf("IntentOffer should be 'offer', got %s", IntentOffer)
	}
	if IntentDone != "done" {
		t.Errorf("IntentDone should be 'done', got %s", IntentDone)
	}
	if IntentFail != "fail" {
		t.Errorf("IntentFail should be 'fail', got %s", IntentFail)
	}
	if IntentDecline != "decline" {
		t.Errorf("IntentDecline should be 'decline', got %s", IntentDecline)
	}
}

func TestNew_UniqueIDs(t *testing.T) {
	msg1 := New("agent", TypeNeed, IntentOffers, "content", "")
	msg2 := New("agent", TypeNeed, IntentOffers, "content", "")

	if msg1.ID == msg2.ID {
		t.Error("expected different IDs for different messages")
	}
	if msg1.CorrID == msg2.CorrID {
		t.Error("expected different CorrIDs for different messages")
	}
}

func TestValidateTypeIntent_ValidCombinations(t *testing.T) {
	tests := []struct {
		typ    string
		intent string
	}{
		{TypeNeed, IntentOffers},
		{TypeNeed, IntentJob},
		{TypeResponse, IntentOffer},
		{TypeResponse, IntentDone},
		{TypeResponse, IntentFail},
		{TypeResponse, IntentDecline},
	}

	for _, tt := range tests {
		t.Run(tt.typ+"/"+tt.intent, func(t *testing.T) {
			if err := ValidateTypeIntent(tt.typ, tt.intent); err != nil {
				t.Errorf("expected valid combination %s/%s, got error: %v", tt.typ, tt.intent, err)
			}
		})
	}
}

func TestValidateTypeIntent_InvalidType(t *testing.T) {
	err := ValidateTypeIntent("invalid", IntentOffers)
	if err == nil {
		t.Error("expected error for invalid type")
	}
}

func TestValidateTypeIntent_InvalidIntent(t *testing.T) {
	tests := []struct {
		typ    string
		intent string
	}{
		{TypeNeed, IntentOffer},   // response intent used with need type
		{TypeNeed, IntentDone},    // response intent used with need type
		{TypeResponse, IntentOffers}, // need intent used with response type
		{TypeResponse, IntentJob},    // need intent used with response type
		{TypeNeed, "bogus"},
		{TypeResponse, "bogus"},
	}

	for _, tt := range tests {
		t.Run(tt.typ+"/"+tt.intent, func(t *testing.T) {
			if err := ValidateTypeIntent(tt.typ, tt.intent); err == nil {
				t.Errorf("expected error for invalid combination %s/%s", tt.typ, tt.intent)
			}
		})
	}
}
