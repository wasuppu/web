package ctrl

import (
	"im/args"
	"im/service"
	"im/utils"
	"net/http"
)

func LoadFriend(w http.ResponseWriter, req *http.Request) {
	var arg args.ContactArg
	utils.Bind(req, &arg)

	users := service.ContactService.SearchFriend(arg.Userid)
	utils.RespOkList(w, users, len(users))
}

func LoadCommunity(w http.ResponseWriter, req *http.Request) {
	var arg args.ContactArg

	utils.Bind(req, &arg)
	comunitys := service.ContactService.SearchComunity(arg.Userid)
	utils.RespOkList(w, comunitys, len(comunitys))
}

func JoinCommunity(w http.ResponseWriter, req *http.Request) {
	var arg args.ContactArg

	utils.Bind(req, &arg)
	err := service.ContactService.JoinCommunity(arg.Userid, arg.Dstid)
	AddGroupId(arg.Userid, arg.Dstid)

	if err != nil {
		utils.RespFail(w, err.Error())
	} else {
		utils.RespOk(w, nil, "")
	}
}

func Addfriend(w http.ResponseWriter, req *http.Request) {
	var arg args.ContactArg
	utils.Bind(req, &arg)

	err := service.ContactService.AddFriend(arg.Userid, arg.Dstid)
	if err != nil {
		utils.RespFail(w, err.Error())
	} else {
		utils.RespOk(w, nil, "好友添加成功")
	}
}
