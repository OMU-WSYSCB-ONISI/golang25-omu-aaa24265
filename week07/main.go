package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/cal", calHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func calHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	op := r.FormValue("op")

	switch op {
	case "+":
		fmt.Fprintf(w, "%d + %d = %d", x, y, x+y)
	case "-":
		fmt.Fprintf(w, "%d - %d = %d", x, y, x-y)
	case "*":
		fmt.Fprintf(w, "%d × %d = %d", x, y, x*y)
	case "/":
		if y == 0 {
			fmt.Fprintln(w, "0では割れません")
		} else {
			fmt.Fprintf(w, "%d ÷ %d = %.2f", x, y, float64(x)/float64(y))
		}
	default:
		fmt.Fprintln(w, "不正な演算子です")
	}
}
