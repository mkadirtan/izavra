package conversation

import "time"

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is a value object representing a single message in a conversation.
type Message struct {
	role      Role
	content   string
	timestamp time.Time
}

func NewMessage(role Role, content string) Message {
	return Message{
		role:      role,
		content:   content,
		timestamp: time.Now(),
	}
}

func (m Message) Role() Role           { return m.role }
func (m Message) Content() string      { return m.content }
func (m Message) Timestamp() time.Time { return m.timestamp }
