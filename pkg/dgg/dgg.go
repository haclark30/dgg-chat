package dgg

import (
	"fmt"
	"log"
	"time"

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

type MockWriter struct {
}

func (w MockWriter) WriteMessage(msg string) {
	log.Println(msg)
}

func (w DggMessageWriter) WriteMessage(msg string) {
	chatMsg := fmt.Sprintf("MSG {\"data\": \"%s\"}", msg)
	w.Ws.WriteMessage(websocket.TextMessage, []byte(chatMsg))
}

type TickMsg time.Time

func (d DggChatModel) writeMessage(msg string) {
	d.Writer.WriteMessage(msg)
}

func (d DggChatModel) Init() tea.Cmd {
	return nil
}

func newMessage() tea.Msg {
	return NewMessage{Nick: "test", Message: "test message"}
}

func (d DggChatModel) Update(msg tea.Msg) (DggChatModel, tea.Cmd) {
	return d, newMessage
}

// func startDggChat() {
// 	interrupt := make(chan os.Signal, 1)
// 	signal.Notify(interrupt, os.Interrupt)
//
// 	u := url.URL{Scheme: "wss", Host: "chat.destiny.gg", Path: "/ws"}
//
// 	h := http.Header{}
// 	h.Add("Cookie", fmt.Sprintf("authtoken=%s", loginKey))
// 	c, r, err := websocket.DefaultDialer.Dial(u.String(), h)
// 	body, _ := io.ReadAll(r.Body)
// 	fmt.Printf("r: %v\n", string(body))
// 	if err != nil {
// 		log.Fatal("Dial error:", err)
// 	}
// 	defer c.Close()
//
// 	go func() {
// 		for {
// 			msgType, message, err := c.ReadMessage()
// 			if err != nil {
// 				log.Println("Read error:", err)
// 				continue
// 			}
// 			switch msgType {
// 			case websocket.TextMessage:
// 				strMsg := string(message)
// 				msgSplit := strings.SplitN(strMsg, " ", 2)
// 				if msgSplit[0] == "MSG" {
// 					log.Println("found other message type: ", msgSplit[1])
// 					var msgJson map[string]any
// 					err := json.Unmarshal([]byte(msgSplit[1]), &msgJson)
// 					if err != nil {
// 						log.Printf("error, got %s", msgSplit[1])
// 					} else {
// 						log.Printf("%s: %s", msgJson["nick"], msgJson["data"])
// 					}
// 				} else {
// 					log.Println("found other message type: ", msgSplit[1])
// 				}
// 			default:
// 				log.Println("found other message type: ", string(message))
// 			}
// 		}
// 	}()
// 	go func() {
// 		for {
// 			reader := bufio.NewReader(os.Stdin)
// 			msg, _ := reader.ReadString('\n')
// 			msg = strings.TrimSuffix(msg, "\n")
// 			chatMsg := fmt.Sprintf("MSG {\"data\": \"%s\"}", msg)
// 			// print(chatMsg)
// 			c.WriteMessage(websocket.TextMessage, []byte(chatMsg))
// 		}
// 	}()
//
// 	<-interrupt
// 	log.Println("Interrupt received. Closing connection.")
// }
