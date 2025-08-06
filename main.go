package main

import (
	"dgg/pkg/dgg"
	"dgg/pkg/tui"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
	_ "github.com/joho/godotenv/autoload"
)

var loginKey = os.Getenv("loginKey")
var _, useMock = os.LookupEnv("useMock")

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

	var dggWriter dgg.MessageWriter
	if useMock {
		log.Println("use mock")
		dggWriter = dgg.MockWriter{}
	} else {
		log.Println("use websocket")
		dggWriter = dgg.DggMessageWriter{Ws: c}
	}

	dggChat := dgg.DggChatModel{Writer: dggWriter}
	p := tea.NewProgram(tui.InitialModel(dggChat), tea.WithAltScreen())

	// start reading messages from the websocket and send them to bubbletea
	done := make(chan struct{})
	go func(done chan struct{}) {
		for {
			select {
			case <-done:
				log.Println("quitting")
				return
			default:
				msgType, message, err := c.ReadMessage()
				if err != nil {
					log.Println("Read error:", err)
					return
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
							log.Println("got message", msgJson)
							msg := dgg.NewMessage{
								Nick:    msgJson["nick"].(string),
								Message: msgJson["data"].(string)}
							p.Send(msg)
						}
					} else {
						log.Println("found other message type: ", msgSplit[0], msgSplit[1])
					}
				}
			}
		}
	}(done)

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
	done <- struct{}{}
	fmt.Println("goodbye")
	log.Println("finally quit")
}
