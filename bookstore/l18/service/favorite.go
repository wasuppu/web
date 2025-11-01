package service

import "bookstore/repository"

type FavoriteService struct {
	favoriteDAO *repository.FavoriteDAO
}

func NewFavoriteService() *FavoriteService {
	return &FavoriteService{
		favoriteDAO: repository.NewFavoriteDAO(),
	}
}

// 添加收藏
func (f *FavoriteService) AddFavorite(userID, bookID int) error {
	return f.favoriteDAO.AddFavorite(userID, bookID)
}

// 取消收藏
func (f *FavoriteService) RemoveFavorite(userID, bookID int) error {
	return f.favoriteDAO.RemoveFavorite(userID, bookID)
}
