package main

import (
	"im/ctrl"
	"log"
	"net/http"
	"strings"
	"text/template"
)

func RegisterView() {
	tpl, err := template.ParseGlob("view/**/*.html")
	if err != nil {
		log.Fatalf("%s", err.Error())
	}

	for _, v := range tpl.Templates() {
		tplname := v.Name()
		if !strings.HasPrefix(tplname, "/") {
			continue
		}

		http.HandleFunc(tplname, func(w http.ResponseWriter, r *http.Request) {
			if err := tpl.ExecuteTemplate(w, tplname, nil); err != nil {
				log.Fatalf("%s", err.Error())
			}
		})
	}
}

func main() {
	http.HandleFunc("/user/login", ctrl.UserLogin)
	http.HandleFunc("/user/register", ctrl.UserRegister)
	http.HandleFunc("/contact/loadcommunity", ctrl.LoadCommunity)
	http.HandleFunc("/contact/loadfriend", ctrl.LoadFriend)
	http.HandleFunc("/contact/joincommunity", ctrl.JoinCommunity)
	http.HandleFunc("/contact/addfriend", ctrl.Addfriend)
	http.HandleFunc("/chat", ctrl.Chat)
	http.HandleFunc("/attach/upload", ctrl.Upload)

	http.Handle("/asset/", http.FileServer(http.Dir(".")))

	RegisterView()

	http.ListenAndServe(":8080", nil)
}
