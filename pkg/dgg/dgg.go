package dgg

import (
	"fmt"
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
)

// Represents a new message coming from dgg chat websocket
type NewMessage struct {
	Nick    string
	Message string
}

type MessageWriter interface {
	WriteMessage(msg string)
}

type DggChatModel struct {
	Writer   MessageWriter
	messages []string
}

type DggMessageWriter struct {
	Ws *websocket.Conn
}

type MockWriter struct{}

func (w MockWriter) WriteMessage(msg string) {
	log.Println(msg)
}

func (w DggMessageWriter) WriteMessage(msg string) {
	chatMsg := fmt.Sprintf("MSG {\"data\": \"%s\"}", msg)
	w.Ws.WriteMessage(websocket.TextMessage, []byte(chatMsg))
}

func (d DggChatModel) Init() tea.Cmd {
	return nil
}
