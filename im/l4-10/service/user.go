package service

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"im/model"
	"im/utils"

	_ "github.com/go-sql-driver/mysql"
)

var UserService userService

type userService struct{}

func (*userService) Register(
	mobile,
	plainpwd,
	nickname,
	avatar,
	sex string) (model.User, error) {

	user := model.User{}
	_, err := DBEngine.Where("mobile=? ", mobile).Get(&user)
	if err != nil {
		return user, err
	}

	if user.Id > 0 {
		return user, errors.New("该手机号已经注册")
	}

	user.Mobile = mobile
	user.Avatar = avatar
	user.Nickname = nickname
	user.Sex = sex
	user.Salt = fmt.Sprintf("%06d", rand.Int31n(10000))
	user.Passwd = utils.MakePasswd(plainpwd, user.Salt)
	user.Createat = time.Now()

	user.Token = fmt.Sprintf("%08d", rand.Int31())

	_, err = DBEngine.InsertOne(&user)

	return user, err
}
