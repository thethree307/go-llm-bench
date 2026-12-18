package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) {
	delay := 20
	if v := r.URL.Query().Get("delay"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			delay = n
		}
	}
	time.Sleep(time.Duration(delay) * time.Millisecond)

	if r.URL.Path == "/fail" {
		http.Error(w, "mock server error", http.StatusInternalServerError)
		return
	}

	//HTTP响应=状态行（代码里面看不到）+响应头+响应体
	w.Header().Set("Content-Type", "application/json") //响应头
	json.NewEncoder(w).Encode(map[string]any{          //响应体
		"choices": []any{ //"choices"=模型可能给多个回复(但是这里只有一个回复）
			map[string]any{ //map[string]any是"choices"是一个元素，也就是”回复“
				"message": map[string]string{"content": "ok"},
			},
		},
	})
}

func main() {
	http.HandleFunc("/fail", handler)
	http.HandleFunc("/ok", handler)
	log.Println("mock LLM 已启动：:8089/ok 和 :8089/fail") //打印一行日志，带时间戳
	err := http.ListenAndServe(":8089", nil)          //启动服务器
	if err != nil {
		log.Fatal(err) //没出错就别退出  log.Fatal  log.Fatal()做两件事:打印错误 + 调 os.Exit(1) 终止程序
	}
	//等价于  log.Fatal(http.ListenAndServe(":8089", nil))
}
