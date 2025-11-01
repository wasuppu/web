package models

import "gorm.io/gorm"

type RoleMenu struct {
	gorm.Model
	RoleId uint `gorm:"column:role_id;type:int(11);" json:"role_id"`
	MenuId uint `gorm:"column:menu_id;type:int(11);" json:"menu_id"`
}

func (table *RoleMenu) TableName() string {
	return "sys_role_menu"
}
