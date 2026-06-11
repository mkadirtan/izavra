package conversation

import "time"

// Conversation is the aggregate root for the chat domain.
// All message mutations flow through this struct.
type Conversation struct {
	id        string
	messages  []Message
	createdAt time.Time
	updatedAt time.Time
}

func New(id string) *Conversation {
	now := time.Now()
	return &Conversation{
		id:        id,
		createdAt: now,
		updatedAt: now,
	}
}

func (c *Conversation) ID() string           { return c.id }
func (c *Conversation) Messages() []Message  { return c.messages }
func (c *Conversation) CreatedAt() time.Time { return c.createdAt }
func (c *Conversation) UpdatedAt() time.Time { return c.updatedAt }

// AddUserMessage appends a user message and updates the timestamp.
func (c *Conversation) AddUserMessage(text string) {
	c.append(NewMessage(RoleUser, text))
}

// AddAssistantMessage appends an assistant message and updates the timestamp.
func (c *Conversation) AddAssistantMessage(text string) {
	c.append(NewMessage(RoleAssistant, text))
}

func (c *Conversation) append(m Message) {
	c.messages = append(c.messages, m)
	c.updatedAt = time.Now()
}
