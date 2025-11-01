package model

import "time"

type Order struct {
	ID          int        `gorm:"primaryKey" json:"id"`
	UserID      int        `gorm:"not null" json:"user_id"`         // 用户ID
	OrderNo     string     `gorm:"not null;unique" json:"order_no"` // 订单号
	TotalAmount int        `gorm:"not null" json:"total_amount"`    // 订单总金额（分）
	Status      int        `gorm:"default:0" json:"status"`         // 订单状态：0-待支付，1-已支付，2-已取消
	IsPaid      bool       `gorm:"default:false" json:"is_paid"`    // 是否已支付
	PaymentTime *time.Time `json:"payment_time"`                    // 支付时间
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (o *Order) TableName() string {
	return "orders"
}
