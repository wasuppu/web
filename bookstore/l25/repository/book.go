package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

// BookDAO 书籍数据访问对象
type BookDAO struct {
	db *gorm.DB
}

// NewBookDAO 创建新的书籍DAO实例
func NewBookDAO() *BookDAO {
	return &BookDAO{
		db: global.GetDB(),
	}
}

// GetHotBooks 获取热销书籍（只返回上架状态）
func (b *BookDAO) GetHotBooks(limit int) ([]*model.Book, error) {
	var books []*model.Book
	err := b.db.Debug().Where("status = ?", 1).Order("sale DESC").Limit(limit).Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

// GetNewBooks 获取新书（只返回上架状态）
func (b *BookDAO) GetNewBooks(limit int) ([]*model.Book, error) {
	var books []*model.Book
	err := b.db.Debug().Where("status = ?", 1).Order("created_at DESC").Limit(limit).Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

// GetBooksByPage 分页获取书籍（只返回上架状态）
func (b *BookDAO) GetBooksByPage(page, pageSize int) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64

	// 获取总数
	err := b.db.Model(&model.Book{}).Debug().Where("status = ?", 1).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = b.db.Debug().Where("status = ?", 1).Offset(offset).Limit(pageSize).Find(&books).Error
	return books, total, err
}

// SearchBooksWithPagination 分页搜索书籍（只返回上架状态）
func (b *BookDAO) SearchBooksWithPagination(keyword string, page, pageSize int) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64

	// 构建搜索条件（只搜索上架状态）
	searchCondition := b.db.Debug().Where("status = ? AND (title LIKE ? OR author LIKE ? OR description LIKE ?)",
		1, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")

	// 获取总数
	err := searchCondition.Model(&model.Book{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = searchCondition.Offset(offset).Limit(pageSize).Find(&books).Error
	if err != nil {
	} else {
	}
	return books, total, err
}

// GetBookByID 根据ID获取书籍（只返回上架状态）
func (b *BookDAO) GetBookByID(id int) (*model.Book, error) {
	var book model.Book
	err := b.db.Debug().Where("status = ?", 1).First(&book, id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

// GetBooksByType 根据类型获取书籍（只返回上架状态）
func (b *BookDAO) GetBooksByType(bookType string) ([]*model.Book, error) {
	var books []*model.Book
	err := b.db.Where("status = ? AND type = ?", 1, bookType).Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, err
}
