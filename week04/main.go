package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/info", infoHandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
	}
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	now := time.Now().In(jst).Format("15:04")
	ua := r.UserAgent()
	fmt.Fprintf(w, "今の時刻は %s で，利用しているブラウザは「%s」ですね。", now, ua)
}
