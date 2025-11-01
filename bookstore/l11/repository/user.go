package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

// UserDAO 用户数据访问对象
type UserDAO struct {
	db *gorm.DB
}

// NewUserDAO 创建新的用户DAO实例
func NewUserDAO() *UserDAO {
	return &UserDAO{
		db: global.GetDB(),
	}
}

// CreateUser 创建用户
func (u *UserDAO) CreateUser(user *model.User) error {
	return u.db.Debug().Create(user).Error
}

// CheckUserExists 检查用户是否存在
func (u *UserDAO) CheckUserExists(username, phone, email string) (bool, error) {
	var count int64

	// 检查用户名是否存在
	err := u.db.Model(&model.User{}).Where("username = ?", username).Count(&count).Error
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// 检查手机号是否存在
	err = u.db.Model(&model.User{}).Where("phone = ?", phone).Count(&count).Error
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// 检查邮箱是否存在
	err = u.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetUserByUsername 根据用户名获取用户
func (u *UserDAO) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := u.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, err
}

// GetUserByID 根据ID获取用户
func (u *UserDAO) GetUserByID(id int) (*model.User, error) {
	var user model.User
	err := u.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (u *UserDAO) UpdateUser(user *model.User) error {
	return u.db.Debug().Save(user).Error
}
