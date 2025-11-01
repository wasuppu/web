package service

import (
	"bookstore/model"
	"bookstore/repository"
)

// BookService 书籍服务
type BookService struct {
	BookDB *repository.BookDAO
}

// NewBookService 创建新的书籍服务实例
func NewBookService() *BookService {
	return &BookService{
		BookDB: repository.NewBookDAO(),
	}
}

// GetHotBooks 获取热销书籍
func (b *BookService) GetHotBooks(limit int) ([]*model.Book, error) {
	return b.BookDB.GetHotBooks(limit)
}

// GetNewBooks 获取新书
func (b *BookService) GetNewBooks(limit int) ([]*model.Book, error) {
	return b.BookDB.GetNewBooks(limit)
}

// GetBooksByPage 分页获取书籍
func (b *BookService) GetBooksByPage(page, pageSize int) ([]*model.Book, int64, error) {
	return b.BookDB.GetBooksByPage(page, pageSize)
}

// SearchBooksWithPagination 分页搜索书籍
func (b *BookService) SearchBooksWithPagination(keyword string, page, pageSize int) ([]*model.Book, int64, error) {
	return b.BookDB.SearchBooksWithPagination(keyword, page, pageSize)
}

// GetBookByID 根据ID获取书籍
func (b *BookService) GetBookByID(id int) (*model.Book, error) {
	return b.BookDB.GetBookByID(id)
}

// GetBooksByType 根据类型获取书籍
func (b *BookService) GetBooksByType(bookType string) ([]*model.Book, error) {
	return b.BookDB.GetBooksByType(bookType)
}
