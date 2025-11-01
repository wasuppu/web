package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"text/template"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-xorm/xorm"
)

var DBEngine *xorm.Engine

func init() {
	drivername := "mysql"
	dsName := "admin:admin@(127.0.0.1:3306)/char?charset=utf8"
	var err error
	DBEngine, err = xorm.NewEngine(drivername, dsName)
	if err != nil {
		log.Fatal(err.Error())
	}

	DBEngine.ShowSQL(true)
	DBEngine.SetMaxOpenConns(2)
	fmt.Println("init data base ok")
}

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
	http.HandleFunc("/user/login", userLogin)
	http.Handle("/asset/", http.FileServer(http.Dir(".")))

	RegisterView()

	http.ListenAndServe(":8080", nil)
}
