package service

import (
	"bookstore/model"
	"bookstore/repository"
	"errors"
	"fmt"
	"time"
)

// OrderService 订单服务
type OrderService struct {
	OrderDAO *repository.OrderDAO
	BookDAO  *repository.BookDAO
}

// NewOrderService 创建新的订单服务实例
func NewOrderService() *OrderService {
	return &OrderService{
		OrderDAO: repository.NewOrderDAO(),
		BookDAO:  repository.NewBookDAO(),
	}
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	UserID int                      `json:"user_id"`
	Items  []CreateOrderItemRequest `json:"items"`
}

// CreateOrderItemRequest 创建订单项请求
type CreateOrderItemRequest struct {
	BookID   int `json:"book_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"` // 价格（元）
}

// CreateOrder 创建订单
func (o *OrderService) CreateOrder(req *CreateOrderRequest) (*model.Order, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("订单项不能为空")
	}

	// 检查库存
	err := o.checkStockAvailability(req.Items)
	if err != nil {
		return nil, err
	}

	// 生成订单号
	orderNo := o.GenerateOrderNo()

	// 计算总金额
	var totalAmount int
	var orderItems []*model.OrderItem

	for _, item := range req.Items {
		subtotal := item.Price * item.Quantity
		totalAmount += subtotal

		orderItems = append(orderItems, &model.OrderItem{
			BookID:   item.BookID,
			Quantity: item.Quantity,
			Price:    item.Price,
			Subtotal: subtotal,
		})
	}

	// 创建订单
	order := &model.Order{
		UserID:      req.UserID,
		OrderNo:     orderNo,
		TotalAmount: totalAmount,
		Status:      0, // 待支付
		IsPaid:      false,
	}

	// 创建订单和订单项
	err = o.OrderDAO.CreateOrderWithItems(order, orderItems)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// checkStockAvailability 检查库存是否充足
func (o *OrderService) checkStockAvailability(items []CreateOrderItemRequest) error {
	for _, item := range items {
		book, err := o.BookDAO.GetBookByID(item.BookID)
		if err != nil {
			return errors.New("图书不存在")
		}

		if book.Status != 1 {
			return errors.New("图书已下架")
		}

		if book.Stock < item.Quantity {
			return errors.New("库存不足")
		}
	}
	return nil
}

// GenerateOrderNo 生成订单号
func (o *OrderService) GenerateOrderNo() string {
	orderNo := fmt.Sprintf("ORD%d", time.Now().UnixNano())
	return orderNo
}

// GetUserOrders 获取用户的订单列表
func (o *OrderService) GetUserOrders(userID int, page, pageSize int) ([]*model.Order, int64, error) {
	return o.OrderDAO.GetUserOrders(userID, page, pageSize)
}

// PayOrder 支付订单
func (o *OrderService) PayOrder(orderID int) error {
	// 检查订单是否存在
	order, err := o.OrderDAO.GetOrderByID(orderID)
	if err != nil {
		return err
	}

	// 检查订单是否已支付
	if order.IsPaid {
		return errors.New("订单已支付")
	}

	err = o.OrderDAO.UpdateOrderStatus(order)
	return err
}
