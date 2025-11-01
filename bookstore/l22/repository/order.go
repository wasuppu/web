package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

// OrderDAO 订单数据访问对象
type OrderDAO struct {
	db *gorm.DB
}

// NewOrderDAO 创建新的订单DAO实例
func NewOrderDAO() *OrderDAO {
	return &OrderDAO{
		db: global.GetDB(),
	}
}

// CreateOrderWithItems 创建订单和订单项
func (o *OrderDAO) CreateOrderWithItems(order *model.Order, items []*model.OrderItem) error {
	err := o.db.Transaction(func(tx *gorm.DB) error {
		// 创建订单
		if err := tx.Create(order).Debug().Error; err != nil {
			return err
		}

		// 创建订单项
		for _, item := range items {
			item.OrderID = order.ID
			if err := tx.Create(item).Error; err != nil {
				return err
			}
		}

		return nil
	})

	return err
}

// GetUserOrders 获取用户的订单列表
func (o *OrderDAO) GetUserOrders(userID int, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64

	// 获取总数
	err := o.db.Debug().Model(&model.Order{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = o.db.Debug().Preload("OrderItems.Book").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&orders).Error

	if err != nil {
		return nil, 0, err
	}
	return orders, total, err
}
