package service

import (
	"bookstore/model"
	"bookstore/repository"
	"encoding/base64"
	"errors"
)

// UserService 用户服务
type UserService struct {
	UserDB *repository.UserDAO
}

// NewUserService 创建新的用户服务实例
func NewUserService() *UserService {
	return &UserService{
		UserDB: repository.NewUserDAO(),
	}
}

// UserRegister 用户注册
func (u *UserService) UserRegister(username, password, phone, email string) error {
	// 1. 检查用户名、邮箱、手机号唯一性
	exists, err := u.checkUserExists(username, phone, email)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("用户名、邮箱或手机号已存在")
	}

	// 2. 密码编码（使用base64）
	encodedPwd := u.encodePassword(password)

	// 3. 调用 DAO 层插入用户
	err = u.createUser(username, encodedPwd, phone, email)
	if err != nil {
		return err
	}
	return nil
}

// encodePassword 密码base64编码
func (u *UserService) encodePassword(password string) string {
	// 使用 base64 编码密码
	encodedPwd := base64.StdEncoding.EncodeToString([]byte(password))
	return encodedPwd
}

// checkUserExists 检查用户是否存在
func (u *UserService) checkUserExists(username, phone, email string) (bool, error) {
	return u.UserDB.CheckUserExists(username, phone, email)
}

// createUser 创建新用户
func (u *UserService) createUser(username, passwordHash, phone, email string) error {
	user := &model.User{
		Username: username,
		Password: passwordHash,
		Phone:    phone,
		Email:    email,
	}
	return u.UserDB.CreateUser(user)
}
