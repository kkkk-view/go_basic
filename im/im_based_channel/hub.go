package main

import "sync/atomic"

type Hub struct {
	broadcast  chan []byte          //需要广播的消息
	servers    map[*Server]struct{} //维护所有Server
	register   chan *Server         //Server注册请求通过管道来接收
	unregister chan *Server         //Server注销请求通过管道来接收
	state      int32
}

func NewHub() *Hub {
	return &Hub{
		servers: make(map[*Server]struct{}),
		//以下都是无缓冲管道，确保server和hub的交互是同步的，即server的请求hub处理完之后server才执行下一步工作
		register:   make(chan *Server),
		unregister: make(chan *Server),
		broadcast:  make(chan []byte),
		state:      0,
	}
}

func (hub *Hub) Run() {
	if atomic.CompareAndSwapInt32(&hub.state, 0, 1) { //只能Run()一次，Run()不支持并发
		for {
			select {
			case server := <-hub.register:
				hub.servers[server] = struct{}{} //注册server
			case server := <-hub.unregister:
				if _, ok := hub.servers[server]; ok { //防止重复注销，一个channel只能被close一次
					delete(hub.servers, server) //注销server
					close(server.send)          //hub从此以后不需要再向该server广播消息了
				}
			case msg := <-hub.broadcast:
				for server := range hub.servers {
					server.send <- msg
				}
			}
		}
	}
}
