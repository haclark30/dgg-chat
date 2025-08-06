package main

import (
	"dgg/pkg/dgg"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gorilla/websocket"
	_ "github.com/joho/godotenv/autoload"
)

const gap = "\n\n"

var loginKey = os.Getenv("loginKey")

type (
	errMsg error
)

type model struct {
	viewport    viewport.Model
	messages    []string
	textarea    textarea.Model
	senderStyle lipgloss.Style
	err         error

	dggChat dgg.DggChatModel
}

func initialModel(dgg dgg.DggChatModel) model {
	log.Println("init model")
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.Focus()

	ta.Prompt = "┃ "
	ta.CharLimit = 280

	ta.SetWidth(30)
	ta.SetHeight(3)

	// Remove cursor line styling
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()

	ta.ShowLineNumbers = false

	vp := viewport.New(30, 5)
	vp.SetContent(`Welcome to the chat room!
Type a message and press Enter to send.`)

	ta.KeyMap.InsertNewline.SetEnabled(false)

	return model{
		textarea:    ta,
		messages:    []string{},
		viewport:    vp,
		senderStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("5")),
		err:         nil,
		dggChat:     dgg,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)
	var cmds []tea.Cmd

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmds = append(cmds, tiCmd)
	cmds = append(cmds, vpCmd)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.textarea.SetWidth(msg.Width)
		m.viewport.Height = msg.Height - m.textarea.Height() - lipgloss.Height(gap)

		if len(m.messages) > 0 {
			// Wrap content before setting it.
			m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width).Render(strings.Join(m.messages, "\n")))
		}
		m.viewport.GotoBottom()
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			fmt.Println(m.textarea.Value())
			return m, tea.Quit
		case tea.KeyEnter:
			// m.messages = append(m.messages, m.senderStyle.Render("You: ")+m.textarea.Value())
			m.dggChat.Writer.WriteMessage(m.textarea.Value())
			// m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width).Render(strings.Join(m.messages, "\n")))
			m.textarea.Reset()
			m.viewport.GotoBottom()
		}
	case dgg.NewMessage:
		m.messages = append(m.messages, fmt.Sprintf("%s: %s", msg.Nick, msg.Message))
		m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width).Render(strings.Join(m.messages, "\n")))
		m.viewport.GotoBottom()
	case errMsg:
		m.err = msg
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	return fmt.Sprintf(
		"%s%s%s",
		m.viewport.View(),
		gap,
		m.textarea.View(),
	)
}
func main() {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()

	u := url.URL{Scheme: "wss", Host: "chat.destiny.gg", Path: "/ws"}
	h := http.Header{}
	h.Add("Cookie", fmt.Sprintf("authtoken=%s", loginKey))
	c, _, err := websocket.DefaultDialer.Dial(u.String(), h)
	if err != nil {
		log.Fatal("Dial error:", err)
	}
	defer c.Close()
	dggWriter := dgg.DggMessageWriter{Ws: c}
	// dggWriter := MockWriter{}
	dggChat := dgg.DggChatModel{Writer: dggWriter}
	log.Println("start")
	p := tea.NewProgram(initialModel(dggChat), tea.WithAltScreen())

	// start reading messages from the websocket and send them to bubbletea
	go func() {
		for {
			msgType, message, err := c.ReadMessage()
			if err != nil {
				log.Println("Read error:", err)
				continue
			}
			switch msgType {
			case websocket.TextMessage:
				strMsg := string(message)
				msgSplit := strings.SplitN(strMsg, " ", 2)
				if msgSplit[0] == "MSG" {
					var msgJson map[string]any
					err := json.Unmarshal([]byte(msgSplit[1]), &msgJson)
					if err != nil {
						log.Printf("error, got %s", msgSplit[1])
					} else {
						msg := dgg.NewMessage{
							Nick:    msgJson["nick"].(string),
							Message: msgJson["message"].(string)}
						p.Send(msg)
					}
				} else {
					log.Println("found other message type: ", msgSplit[0], msgSplit[1])
				}
			}
		}
	}()

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
