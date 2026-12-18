package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Status  int           //状态码
	Latency time.Duration //耗时
	Err     error
}

// 单次请求函数    ctx:超时规则     client:工具      url:目的地址
func send(ctx context.Context, client *http.Client, url string) Result { //这三个参数都是在 main() 里准备好，传进来给 send 用。
	start := time.Now()                                          //1.记录开始时间
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil) //2.造请求
	if err != nil {
		return Result{Err: err, Latency: time.Since(start)} //失败路径不填 Status
	}
	resp, err := client.Do(req) //3.真正发出去（*Response，error）
	if err != nil {
		return Result{Err: err, Latency: time.Since(start)}
	}
	defer resp.Body.Close()
	return Result{Status: resp.StatusCode, Latency: time.Since(start)} //记录本次数据（成功路径不填 Err）
}

// 分位函数
func percentile(sorted []time.Duration, p float64) time.Duration { //[]time.Duration耗时切片
	if len(sorted) == 0 { //无结果
		return 0
	}
	idx := int(math.Ceil(float64(len(sorted))*p)) - 1 //idx就是从0开始的切片下标，范围是0~len-1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// 报告函数
func report(results []Result) { //把所有结果汇总成一张表
	var latencies []time.Duration
	ok, fail := 0, 0         //初始化成功数和失败数
	errs := map[string]int{} //错误描述+出现次数(错误表）

	for _, r := range results {
		latencies = append(latencies, r.Latency)
		switch {
		case r.Err != nil:
			fail++
			errs["超时/网络错误"]++
		case r.Status >= 200 && r.Status < 300: //只有2xx算成功
			ok++
		default:
			fail++
			errs[fmt.Sprintf("HTTP %d", r.Status)]++ //错误按状态码计入分布
		}
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] }) //sort.Slice(x,)原地修改x切片
	total := len(results)                                                             //总请求数=所有请求次数加一起

	//开始输出
	//标题
	fmt.Println("=== LLM API 并发测试报告 ===")
	//汇总
	fmt.Printf("总共请求%d次 成功%d次 失败%d次 成功率%.1f%%\n", //%.1f表示一个小数，%%一个百分号
		total, ok, fail, float64(ok)/float64(total)*100)
	//延迟行
	fmt.Printf("延迟 p50=%v p95=%v p99=%v\n",
		percentile(latencies, 0.5),
		percentile(latencies, 0.95),
		percentile(latencies, 0.99))
	//错误分布标题
	fmt.Println("错误分布")
	for k, v := range errs { //遍历错误map
		fmt.Printf("%s:%d\n", k, v) //打印每个错误描述+出现次数
	}
}

func main() {
	//用标准库 flag 读命令行参数   name:跑的时候写 -endpoints、-n 来传值;    value:用户不传时的默认值       usage:说明
	endpointsFlag := flag.String("endpoints", "http://127.0.0.1:8089/ok?delay=20", "端点列表用逗号分隔") //指定被测端点
	total := flag.Int("n", 100, "总请求数")
	conc := flag.Int("c", 10, "并发数")
	timeoutMS := flag.Int("timeout", 3000, "单次超时（毫秒）")
	flag.Parse()

	endpoints := strings.Split(*endpointsFlag, ",") //拆成端点切片
	client := &http.Client{}
	//make (chan 类型， 容量)
	sem := make(chan struct{}, *conc)    //管"同时最多跑几个"
	results := make(chan Result, *total) //管"结果往哪放"
	var wg sync.WaitGroup                //用来等所有 goroutine 干完活

	for i := 0; i < *total; i++ {
		wg.Add(1)         // 登记：又多了一个要等的
		sem <- struct{}{} //拿令牌（限流）
		//  goroutine
		go func(i int) {
			defer wg.Done()          //提前说好：结束一个就减一
			defer func() { <-sem }() //还令牌

			//func WithTimeout:从一个起点上下文派生出一个"带闹钟"的新上下文              //× time.Millisecond：每个数字当 1 毫秒算，3000 × 1毫秒 = 3秒
			reqCtx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeoutMS)*time.Millisecond)
			defer cancel() //请求结束就释放

			url := endpoints[i%len(endpoints)] //"第 i 个请求，轮到哪个地址了？"
			R := send(reqCtx, client, url)
			results <- R
			//等价于results <- send(reqCtx,client,url)   从里往外看
		}(i) //传参
	}

	wg.Wait()      //等所有 goroutine 干完（必须在循环外、close 之前）
	close(results) //结果收齐了才关通道

	var all []Result
	for r := range results { //遍历通道，把结果收集到切片
		all = append(all, r)
	}
	report(all)
}
