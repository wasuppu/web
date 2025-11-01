package main

import (
	"net/http"
)

func main() {
	http.HandleFunc("/user/login", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		mobile := r.PostForm.Get("mobile")
		passwd := r.PostForm.Get("passwd")

		loginok := false
		if mobile == "18600000000" && passwd == "123456" {
			loginok = true
		}

		str := `{"code": 0, "data": {"id": 1, "token: "test"}}`
		if !loginok {
			str = `{"code": -1, "msg": "密码不正确"}`
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(str))
	})
	http.ListenAndServe(":8080", nil)
}
