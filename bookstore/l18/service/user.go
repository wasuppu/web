package service

import (
	"bookstore/jwt"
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

// LoginResponse 登录响应结构
type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int64     `json:"expires_in"`
	UserInfo     *UserInfo `json:"user_info"`
}

type UserInfo struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

// UserLogin 用户登录（不带验证码）
func (u *UserService) UserLogin(username, password string) (*LoginResponse, error) {
	// 1. 获取用户信息
	user, err := u.UserDB.GetUserByUsername(username)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	// 2. 验证密码
	if !u.verifyPassword(password, user.Password) {
		return nil, errors.New("密码错误")
	}
	// 3. 生成 JWT Token 对
	tokenResponse, err := jwt.GenerateTokenPair(uint(user.ID), user.Username)
	if err != nil {
		return nil, errors.New("生成 token 失败")
	}

	// 4. 构建登录响应
	response := &LoginResponse{
		AccessToken:  tokenResponse.AccessToken,
		RefreshToken: tokenResponse.RefreshToken,
		ExpiresIn:    tokenResponse.ExpiresIn,
		UserInfo: &UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Phone:    user.Phone,
		},
	}

	return response, nil
}

// verifyPassword 验证密码
func (u *UserService) verifyPassword(inputPassword, storedPassword string) bool {
	// 将输入的密码进行base64编码
	encodedInput := u.encodePassword(inputPassword)
	// 直接比较编码后的密码
	return encodedInput == storedPassword
}

// GetUserByID 根据用户ID获取用户信息
func (u *UserService) GetUserByID(userID int) (*model.User, error) {
	user, err := u.UserDB.GetUserByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	return user, nil
}

// UpdateUserInfo 更新用户信息
func (u *UserService) UpdateUserInfo(user *model.User) error {
	// 1. 检查用户是否存在
	existingUser, err := u.UserDB.GetUserByID(user.ID)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 2. 更新用户信息
	existingUser.Phone = user.Phone
	existingUser.Email = user.Email
	existingUser.Avatar = user.Avatar

	// 3. 调用 DAO 层更新用户信息
	err = u.UserDB.UpdateUser(existingUser)
	if err != nil {
		return errors.New("更新用户信息失败")
	}
	return nil
}

// ChangePassword 修改密码
func (u *UserService) ChangePassword(userID int, oldPassword, newPassword string) error {
	// 1. 获取用户信息
	user, err := u.UserDB.GetUserByID(userID)
	if err != nil {
		return errors.New("用户不存在")
	}

	// 2. 验证旧密码
	if !u.verifyPassword(oldPassword, user.Password) {
		return errors.New("原密码错误")
	}

	// 3. 编码新密码
	encodedNewPassword := u.encodePassword(newPassword)

	// 4. 更新密码
	user.Password = encodedNewPassword
	err = u.UserDB.UpdateUser(user)
	if err != nil {
		return errors.New("密码修改失败")
	}

	return nil
}
