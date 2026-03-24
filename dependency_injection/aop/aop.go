package main

import (
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// 记录Query接口的累积调用次数（go进程重启时计数会清0）
	callAcc = promauto.NewCounterVec(prometheus.CounterOpts{Name: "call_acc"}, []string{"group", "biz", "ifc"})
	latency = promauto.NewGaugeVec(prometheus.GaugeOpts{Name: "latency"}, []string{"group", "biz", "ifc"})
)

func Query(writer http.ResponseWriter, request *http.Request) {
	time.Sleep(time.Duration(rand.IntN(100)) * time.Millisecond)
	writer.Write([]byte("OK")) // 业务逻辑
}

type MyHandler func(writer http.ResponseWriter, request *http.Request)

func MetricMiddleWare(handler MyHandler) MyHandler {
	return MyHandler(func(writer http.ResponseWriter, request *http.Request) {
		fmt.Println("enter MetricMiddleWare")
		begin := time.Now()
		path := request.URL.Path
		callAcc.WithLabelValues("tianmao", "order", path).Inc()
		handler(writer, request)
		latency.WithLabelValues("tianmao", "order", path).Set(float64(time.Since(begin).Milliseconds()))

	})
}

func LoggingMiddleWare(handler MyHandler) MyHandler {
	return MyHandler(func(writer http.ResponseWriter, request *http.Request) {
		fmt.Println("enter LoggingMiddleWare")
		body, _ := io.ReadAll(request.Body)
		log.Printf("request body: %s", string(body))
		handler(writer, request) // 业务逻辑
	})
}

type MiddleWare func(MyHandler) MyHandler
type MiddleWareChain []MiddleWare

func NewMiddleWareChain() *MiddleWareChain {
	chain := new(MiddleWareChain)
	*chain = make([]MiddleWare, 0, 10)
	return chain
}

func (chain *MiddleWareChain) Use(mw MiddleWare) {
	*chain = append(*chain, mw)
}

func (chain *MiddleWareChain) Serve(hander MyHandler) MyHandler {
	result := hander
	for _, mw := range *chain { // 顺序遍历chain，意味着先Use谁谁包在里面，后Use谁谁包在外面。包在最外面的最先执行
		result = mw(result)
	}
	return result
}

func main() {
	go RPC()

	chain := NewMiddleWareChain()
	chain.Use(MetricMiddleWare)
	chain.Use(LoggingMiddleWare)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /query", chain.Serve(Query))

	mux.HandleFunc("GET /metrics", func(writer http.ResponseWriter, request *http.Request) {
		promhttp.Handler().ServeHTTP(writer, request)
	})
	if err := http.ListenAndServe("127.0.0.1:5678", mux); err != nil {
		panic(err)
	}
}

func RPC() {
	for {
		http.PostForm("http://127.0.0.1:5678/query", url.Values{"name": []string{"dqq"}, "city": []string{"BeiJing"}})
		time.Sleep(time.Duration(rand.IntN(100)) * time.Millisecond)
	}
}
