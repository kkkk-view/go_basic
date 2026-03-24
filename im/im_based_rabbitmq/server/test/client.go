package main

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	conn, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:5678/speak", nil)
	if err != nil {
		conn = nil
		log.Printf("connect to websocket server failed: %s", err)
		return
	} else {
		// 收到ping后，默认情况就会自动返回pong
		conn.SetPingHandler(func(appData string) error {
			log.Println("receive ping message")
			conn.WriteMessage(websocket.PongMessage, nil)
			log.Println("write pong message")
			return nil
		})
		// 收到CloseMessage后，默认行为就是关闭连接
		conn.SetCloseHandler(func(code int, text string) error {
			log.Println("receive close message")
			conn.Close()
			return nil
		})
		conn.ReadMessage() //只需要调一次ReadMessage()，就激活了PingHandler、PongHandler、CloseHandler
		time.Sleep(time.Second)
	}
	time.Sleep(time.Hour)
}

// go run ./im/im_based_rabbitmq/server/test
