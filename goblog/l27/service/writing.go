package service

import (
	"goblog/config"
	"goblog/dao"
	"goblog/models"
	"log"
)

func Writing() (wr models.WritingRes) {
	wr.Title = config.Cfg.Viewer.Title
	wr.CdnURL = config.Cfg.System.CdnURL
	category, err := dao.GetAllCategory()
	if err != nil {
		log.Println(err)
		return
	}
	wr.Categories = category
	return
}
