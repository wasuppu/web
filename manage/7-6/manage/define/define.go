package define

import (
	"github.com/dgrijalva/jwt-go"
	"time"
)

var (
	// 密钥
	Jwtkey = "sys-admin"
	// token有效期，7天
	TokenExpire = time.Now().Add(time.Second * 3600 * 24 * 7).Unix()
	// 刷新token有效期14天
	RefreshTokenExpire = time.Now().Add(time.Second * 3600 * 24 * 14).Unix()
	// 默认分页没有显示条数
	DefaultSize = 10
)

type UserClaim struct {
	Id      uint
	Name    string
	IsAdmin bool // 是否超管
	RoleId  uint // 所属角色
	jwt.StandardClaims
}
