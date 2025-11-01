package repository

import (
	"bookstore/global"
	"bookstore/model"
	"errors"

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

// GetOrderByID 根据ID获取订单
func (o *OrderDAO) GetOrderByID(id int) (*model.Order, error) {
	var order model.Order
	err := o.db.Debug().Preload("OrderItems.Book").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, err
}

// UpdateOrderStatus 更新订单状态
func (o *OrderDAO) UpdateOrderStatus(order *model.Order) error {
	// return o.db.Debug().Model(&model.Order{}).Where("id = ?", orderID).Update("status", status).Error

	// 使用事务处理支付和库存更新
	err := o.db.Debug().Transaction(func(tx *gorm.DB) error {
		// 再次检查库存（防止并发问题）
		for _, item := range order.OrderItems {
			var book model.Book
			if err := tx.First(&book, item.BookID).Error; err != nil {
				return errors.New("图书不存在")
			}
			if book.Stock < item.Quantity {
				return errors.New("库存不足")
			}
		}

		// 标记订单为已支付
		if err := tx.Model(&model.Order{}).
			Where("id = ?", order.ID).
			Updates(map[string]any{
				"status":       1,
				"is_paid":      true,
				"payment_time": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}

		// 更新图书库存和销售量
		for _, item := range order.OrderItems {
			if err := tx.Model(&model.Book{}).
				Where("id = ?", item.BookID).
				Updates(map[string]any{
					"stock": gorm.Expr("stock - ?", item.Quantity),
					"sale":  gorm.Expr("sale + ?", item.Quantity),
				}).Error; err != nil {
				return err
			}
		}

		return nil
	})

	return err
}
