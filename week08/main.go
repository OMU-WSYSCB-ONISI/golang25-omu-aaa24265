package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/score", scoreHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func scoreHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	data := r.FormValue("scores")
	tokens := strings.Split(data, ",")

	var sum, count int
	dist := make([]int, 11) // 0〜100を10点刻みで分布（11区分）

	for _, t := range tokens {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		score, err := strconv.Atoi(t)
		if err != nil || score < 0 || score > 100 {
			continue // 無効な点数は無視
		}
		sum += score
		count++
		index := score / 10
		if index == 10 { // 100点は最後の区分
			dist[10]++
		} else {
			dist[index]++
		}
	}

	if count == 0 {
		fmt.Fprintln(w, "有効な得点が入力されていません。")
		return
	}

	avg := float64(sum) / float64(count)
	fmt.Fprintf(w, "平均点：%.2f\n", avg)

	// 分布表示
	for i := 0; i < len(dist); i++ {
		var label string
		if i == 10 {
			label = "100点"
		} else {
			label = fmt.Sprintf("%2d〜%2d点", i*10, i*10+9)
		}
		fmt.Fprintf(w, "%s：%d人\n", label, dist[i])
	}
}
