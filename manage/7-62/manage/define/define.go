package define

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

var (
	Jwtkey             = "sys-admin"
	TokenExpire        = time.Now().Add(time.Second * 3600 * 24 * 7).Unix()
	RefreshTokenExpire = time.Now().Add(time.Second * 3600 * 24 * 14).Unix()
	DefaultSize        = 10
)

type UserClaim struct {
	Id      uint
	Name    string
	IsAdmin bool
	RoleId  uint
	jwt.StandardClaims
}
