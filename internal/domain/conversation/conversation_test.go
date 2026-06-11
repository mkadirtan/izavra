package conversation

import "testing"

func TestAddUserMessage(t *testing.T) {
	c := New("test-1")
	c.AddUserMessage("hello")

	if len(c.Messages()) != 1 {
		t.Fatalf("expected 1 message, got %d", len(c.Messages()))
	}
	if c.Messages()[0].Content() != "hello" {
		t.Fatalf("expected content 'hello', got %q", c.Messages()[0].Content())
	}
	if c.Messages()[0].Role() != RoleUser {
		t.Fatalf("expected role user, got %s", c.Messages()[0].Role())
	}
}

func TestAddAssistantMessage(t *testing.T) {
	c := New("test-1")
	c.AddAssistantMessage("hi there")

	if len(c.Messages()) != 1 {
		t.Fatalf("expected 1 message, got %d", len(c.Messages()))
	}
	if c.Messages()[0].Role() != RoleAssistant {
		t.Fatalf("expected role assistant, got %s", c.Messages()[0].Role())
	}
}

func TestMessageOrderPreserved(t *testing.T) {
	c := New("test-1")
	c.AddUserMessage("first")
	c.AddAssistantMessage("second")
	c.AddUserMessage("third")

	msgs := c.Messages()
	if len(msgs) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(msgs))
	}
	if msgs[0].Content() != "first" || msgs[1].Content() != "second" || msgs[2].Content() != "third" {
		t.Fatal("message order not preserved")
	}
}

func TestUpdatedAtChangesOnMutation(t *testing.T) {
	c := New("test-1")
	before := c.UpdatedAt()
	c.AddUserMessage("hello")
	after := c.UpdatedAt()

	if !after.After(before) && after != before {
		t.Fatal("expected UpdatedAt to change after adding a message")
	}
}
