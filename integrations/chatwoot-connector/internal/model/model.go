package model

import "time"

// WatchdogProbeMarker prefixes the self-message the instance watchdog sends to
// verify that WhatsApp is really routing messages to the linked device. The
// connector never syncs messages containing this marker to Chatwoot.
const WatchdogProbeMarker = "[connector-watchdog]"

// ConnectorSetting is a generic key/value row for connector-wide settings that
// must be changeable at runtime without a redeploy (e.g. watchdog toggle).
type ConnectorSetting struct {
	Key   string `json:"key" gorm:"size:191;primaryKey"`
	Value string `json:"value" gorm:"type:text"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

type ChatwootConfig struct {
	InstanceID string `json:"instanceId" gorm:"type:uuid;primaryKey"`

	Enabled bool `json:"enabled" gorm:"default:false"`

	URL             string `json:"url"`
	AccountID       string `json:"accountId"`
	Token           string `json:"token"`
	InboxID         int    `json:"inboxId"`
	InboxIdentifier string `json:"inboxIdentifier"`

	SignMsg             bool `json:"signMsg" gorm:"default:true"`
	ReopenConversation  bool `json:"reopenConversation" gorm:"default:true"`
	ConversationPending bool `json:"conversationPending" gorm:"default:false"`
	MergeBrazilContacts bool `json:"mergeBrazilContacts" gorm:"default:true"`
	ImportContacts      bool `json:"importContacts" gorm:"default:true"`
	ImportMessages      bool `json:"importMessages" gorm:"default:true"`

	DaysLimitImportMessages int    `json:"daysLimitImportMessages" gorm:"default:3"`
	NameInbox               string `json:"nameInbox"`
	SignDelimiter           string `json:"signDelimiter" gorm:"default:'\\n'"`
	Organization            string `json:"organization"`
	Logo                    string `json:"logo"`
	IgnoreJids              string `json:"ignoreJids" gorm:"type:text"`

	WebhookSecret string `json:"webhookSecret"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

type ChatwootBinding struct {
	ID uint `json:"id" gorm:"primaryKey"`

	InstanceID string `json:"instanceId" gorm:"type:uuid;index:idx_chatwoot_binding_instance_jid,unique;index:idx_chatwoot_binding_instance_conversation,unique"`
	RemoteJID  string `json:"remoteJid" gorm:"size:191;index:idx_chatwoot_binding_instance_jid,unique"`

	ContactID      int    `json:"contactId"`
	ConversationID int    `json:"conversationId" gorm:"index:idx_chatwoot_binding_instance_conversation,unique"`
	SourceID       string `json:"sourceId"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

// ChatwootIdentityAlias keeps the WhatsApp LID-to-phone relationship learned
// from later events. The first event for a contact may contain only a LID; once
// WhatsApp includes SenderAlt/RecipientAlt, subsequent LID-only events can be
// routed to the same Chatwoot conversation.
type ChatwootIdentityAlias struct {
	InstanceID   string `json:"instanceId" gorm:"type:uuid;primaryKey"`
	AliasJID     string `json:"aliasJid" gorm:"column:alias_j_id;size:191;primaryKey"`
	CanonicalJID string `json:"canonicalJid" gorm:"column:canonical_j_id;size:191;index:idx_chatwoot_identity_canonical"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

// ChatwootMessageReceipt links a WhatsApp message the connector sent (by the ID
// the connector assigned to it) to the Chatwoot message, so WhatsApp delivery and
// read receipts can update the message status in Chatwoot (✓, ✓✓, read).
type ChatwootMessageReceipt struct {
	ID uint `json:"id" gorm:"primaryKey"`

	InstanceID        string `json:"instanceId" gorm:"size:191;uniqueIndex:idx_chatwoot_receipt_message"`
	WhatsAppMessageID string `json:"whatsAppMessageId" gorm:"size:191;uniqueIndex:idx_chatwoot_receipt_message"`
	ConversationID    int    `json:"conversationId"`
	ChatwootMessageID int    `json:"chatwootMessageId" gorm:"index:idx_chatwoot_receipt_chatwoot_message"`
	// Status is the last status sent to Chatwoot: sent, delivered or read; or
	// deleted once the agent deleted the message and it was revoked on WhatsApp.
	Status string `json:"status" gorm:"size:20"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime;index:idx_chatwoot_receipt_created"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

// ChatwootSyncedMessage records each WhatsApp message already mirrored to
// Chatwoot. WhatsApp sometimes delivers an old message again (the phone comes
// back online, history sync, a reconnect); the in-memory cache only covers 24 h,
// so without this the message was created again and the robot answered it.
type ChatwootSyncedMessage struct {
	InstanceID string `json:"instanceId" gorm:"size:191;primaryKey"`
	SourceID   string `json:"sourceId" gorm:"size:191;primaryKey"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime;index:idx_chatwoot_synced_created"`
}

// ChatwootOutboundJob is a durable copy of a Chatwoot webhook that Evolution
// could not send to WhatsApp. FailedAt keeps terminal failures for audit while
// excluding them from the retry queue.
type ChatwootOutboundJob struct {
	ID uint `json:"id" gorm:"primaryKey"`

	InstanceID        string `json:"instanceId" gorm:"type:uuid;uniqueIndex:idx_chatwoot_outbound_message"`
	ChatwootMessageID string `json:"chatwootMessageId" gorm:"size:191;uniqueIndex:idx_chatwoot_outbound_message"`
	Payload           []byte `json:"-" gorm:"type:bytea"`

	Attempts      int        `json:"attempts" gorm:"default:0"`
	NextAttemptAt time.Time  `json:"nextAttemptAt" gorm:"index:idx_chatwoot_outbound_due"`
	LastError     string     `json:"lastError" gorm:"type:text"`
	FailedAt      *time.Time `json:"failedAt,omitempty" gorm:"index:idx_chatwoot_outbound_failed"`
	// AgentNotifiedAt records when the agents got the private note saying the
	// reply is waiting for the WhatsApp number to reconnect.
	AgentNotifiedAt *time.Time `json:"agentNotifiedAt,omitempty"`

	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

type SetChatwootPayload struct {
	Enabled bool `json:"enabled"`

	AccountID string `json:"accountId"`
	Token     string `json:"token"`
	URL       string `json:"url"`
	InboxID   int    `json:"inboxId"`

	InboxIdentifier string `json:"inboxIdentifier"`

	SignMsg             bool `json:"signMsg"`
	ReopenConversation  bool `json:"reopenConversation"`
	ConversationPending bool `json:"conversationPending"`
	MergeBrazilContacts bool `json:"mergeBrazilContacts"`
	ImportContacts      bool `json:"importContacts"`
	ImportMessages      bool `json:"importMessages"`

	DaysLimitImportMessages int      `json:"daysLimitImportMessages"`
	NameInbox               string   `json:"nameInbox"`
	SignDelimiter           string   `json:"signDelimiter"`
	Organization            string   `json:"organization"`
	Logo                    string   `json:"logo"`
	IgnoreJids              []string `json:"ignoreJids"`
	WebhookSecret           string   `json:"webhookSecret"`
}

type ChatwootConfigView struct {
	Enabled bool `json:"enabled"`

	AccountID string `json:"accountId"`
	Token     string `json:"token"`
	URL       string `json:"url"`
	InboxID   int    `json:"inboxId"`

	InboxIdentifier string `json:"inboxIdentifier"`

	SignMsg             bool `json:"signMsg"`
	ReopenConversation  bool `json:"reopenConversation"`
	ConversationPending bool `json:"conversationPending"`
	MergeBrazilContacts bool `json:"mergeBrazilContacts"`
	ImportContacts      bool `json:"importContacts"`
	ImportMessages      bool `json:"importMessages"`

	DaysLimitImportMessages int      `json:"daysLimitImportMessages"`
	NameInbox               string   `json:"nameInbox"`
	SignDelimiter           string   `json:"signDelimiter"`
	Organization            string   `json:"organization"`
	Logo                    string   `json:"logo"`
	IgnoreJids              []string `json:"ignoreJids"`
	WebhookSecret           string   `json:"webhookSecret"`
}
