package ctrl

import (
	"fmt"
	"im/model"
	"im/service"
	"im/utils"
	"math/rand"
	"net/http"
)

func UserLogin(w http.ResponseWriter, r *http.Request) {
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
		utils.RespOk(w, data, "")
	} else {
		utils.RespFail(w, "密码不正确")
	}
}

func UserRegister(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	mobile := r.PostForm.Get("mobile")
	plainpwd := r.PostForm.Get("passwd")
	nickname := fmt.Sprintf("user%06d", rand.Int31())
	avatar := ""
	sex := model.SEX_UNKNOW

	user, err := service.UserService.Register(mobile, plainpwd, nickname, avatar, sex)
	if err != nil {
		utils.RespFail(w, err.Error())
	} else {
		utils.RespOk(w, user, "")
	}
}
