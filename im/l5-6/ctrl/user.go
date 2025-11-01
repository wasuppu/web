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

	user, err := service.UserService.Login(mobile, passwd)

	if err != nil {
		utils.RespFail(w, err.Error())
	} else {
		utils.RespOk(w, user, "")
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
