package messages

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type NeedyMessage struct {
	ID        string    `json:"id"`
	CorrID    string    `json:"correlation_id"`
	Timestamp time.Time `json:"timestamp"`
	From      string    `json:"from"`
	Type      string    `json:"type"`   // "need" or "response"
	Intent    string    `json:"intent"` // "offers", "job", "offer", etc
	To        string    `json:"to,omitempty"`
	Content   string    `json:"content"`
	Payload   string    `json:"payload_ref,omitempty"`
}

const (
	TypeNeed     = "need"
	TypeResponse = "response"

	IntentOffers  = "offers"
	IntentJob     = "job"
	IntentOffer   = "offer"
	IntentDone    = "done"
	IntentFail    = "fail"
	IntentDecline = "decline"
)

// validIntents maps each message type to its valid intents.
var validIntents = map[string]map[string]bool{
	TypeNeed: {
		IntentOffers: true,
		IntentJob:    true,
	},
	TypeResponse: {
		IntentOffer:   true,
		IntentDone:    true,
		IntentFail:    true,
		IntentDecline: true,
	},
}

// ValidateTypeIntent checks that the type/intent combination is valid.
func ValidateTypeIntent(typ, intent string) error {
	intents, ok := validIntents[typ]
	if !ok {
		return fmt.Errorf("invalid message type: %q", typ)
	}
	if !intents[intent] {
		return fmt.Errorf("invalid intent %q for message type %q", intent, typ)
	}
	return nil
}

// New creates a new message with defaults.
func New(from string, typ string, intent string, content string, corrID string) *NeedyMessage {
	id := uuid.New().String()

	// If corrID is empty, generate new one (for initial needs)
	// For responses, caller handles passing existing CorrID
	if corrID == "" {
		corrID = uuid.New().String()
	}

	return &NeedyMessage{
		ID:        id,
		CorrID:    corrID,
		Timestamp: time.Now().UTC(),
		From:      from,
		Type:      typ,
		Intent:    intent,
		Content:   content,
	}
}
