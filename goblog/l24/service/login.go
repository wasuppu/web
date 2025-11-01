package service

import (
	"errors"
	"goblog/dao"
	"goblog/models"
	"goblog/utils"
)

func Login(userName, passwd string) (*models.LoginRes, error) {
	passwd = utils.Md5Crypt(passwd, "mszlu")

	user := dao.GetUser(userName, passwd)
	if user == nil {
		return nil, errors.New("账号密码不正确")
	}
	uid := user.Uid

	token, err := utils.Award(&uid)
	if err != nil {
		return nil, errors.New("token未能生成")
	}

	userInfo := models.UserInfo{
		Uid:      user.Uid,
		UserName: user.UserName,
		Avatar:   user.Avatar,
	}

	lr := &models.LoginRes{
		Token:    token,
		UserInfo: userInfo,
	}

	return lr, nil
}
