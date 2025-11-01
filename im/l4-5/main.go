package main

import (
	"encoding/json"
	"log"
	"net/http"
	"text/template"
)

func userLogin(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	mobile := r.PostForm.Get("mobile")
	passwd := r.PostForm.Get("passwd")

	loginok := false
	if mobile == "18600000000" && passwd == "123456" {
		loginok = true
	}

	if loginok {
		data := make(map[string]any)
		data["id"] = 1
		data["token"] = "test"
		Resp(w, 0, data, "")
	} else {
		Resp(w, -1, nil, "密码不正确")
	}

}

type H struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

func Resp(w http.ResponseWriter, code int, data any, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	h := H{
		Code: code,
		Msg:  msg,
		Data: data,
	}
	ret, err := json.Marshal(h)
	if err != nil {
		log.Println(err)
	}
	w.Write(ret)
}

func main() {
	http.HandleFunc("/user/login", userLogin)
	http.Handle("/asset/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/user/login.shtml", func(w http.ResponseWriter, r *http.Request) {
		tpl, err := template.ParseFiles("view/user/login.html")
		if err != nil {
			log.Fatalf("%s", err.Error())
		}
		tpl.ExecuteTemplate(w, "/user/login.shtml", nil)
	})

	http.ListenAndServe(":8080", nil)
}
