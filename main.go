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
					switch msgSplit[0] {
					case dgg.Message:
						var msg dgg.NewMessage
						json.NewDecoder(strings.NewReader(msgSplit[1])).Decode(&msg)
						log.Println("got msg: ", msg)
						p.Send(msg)
					case dgg.History:
						// history is a list of messages, so send them through this recursively?
						msgSplitEnd := len(msgSplit[1]) - 2
						var msg dgg.HistoryMessage = strings.Split(
							msgSplit[1][2:msgSplitEnd], "\",\"")
						log.Println("history message: ", msg[0])
						log.Println("history message: ", msg[len(msg)-1])
					case dgg.Names:
						// populate initial nick list
						var msg dgg.NamesMessage
						json.NewDecoder(strings.NewReader(msgSplit[1])).Decode(&msg)
					case dgg.Join:
						// add to nick list
					case dgg.Quit:
						// remove from nick list
					default:
						log.Println("found other message type: ", msgSplit[0])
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
