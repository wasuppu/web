package models

import "gorm.io/gorm"

type SysMenu struct {
	gorm.Model
	ParentId      uint   `gorm:"column:parent_id;type:int(11);" json:"parent_id"`
	Name          string `gorm:"column:name;type:varchar(100);" json:"name"`
	WebIcon       string `gorm:"column:web_icon;type:varchar(100);" json:"web_icon"`
	Path          string `gorm:"column:path;type:varchar(255);" json:"path"`
	Sort          int    `gorm:"column:sort;type:int(11);default:0;" json:"sort"`
	Level         int    `gorm:"column:level;type:tinyint(1);default:0;" json:"level"`
	ComponentName string `gorm:"column:component_name;type:varchar(100);" json:"component_name"`
}

func (table *SysMenu) TableName() string {
	return "sys_menu"
}

func GetMenuList() *gorm.DB {
	tx := DB.Model(new(SysMenu)).Select("id,name,web_icon,sort,path,level,component_name,parent_id").Order("sort ASC")
	return tx
}
