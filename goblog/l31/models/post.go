package models

import (
	"goblog/config"
	"html/template"
	"time"
)

type Post struct {
	Pid        int       `orm:"pid" json:"pid"`
	Title      string    `orm:"title" json:"title"`
	Slug       string    `orm:"slug" json:"slug"`
	Content    string    `orm:"content" json:"content"`
	Markdown   string    `orm:"markdown" json:"markdown"`
	CategoryId int       `orm:"category_id" json:"categoryId"`
	UserId     int       `orm:"user_id" json:"userId"`
	ViewCount  int       `orm:"view_content" json:"viewCount"`
	Type       int       `orm:"type" json:"type"`
	CreateAt   time.Time `orm:"create_at" json:"createAt"`
	UpdateAt   time.Time `orm:"updateAt" json:"updateAt"`
}

type PostMore struct {
	Pid          int           `json:"pid"`
	Title        string        `json:"title"`
	Slug         string        `json:"slug"`
	Content      template.HTML `json:"content"`
	CategoryId   int           `json:"categoryId"`
	CategoryName string        `json:"categoryName"`
	UserId       int           `json:"userId"`
	UserName     string        `json:"userName"`
	ViewCount    int           `json:"viewCount"`
	Type         int           `json:"type"`
	CreateAt     string        `json:"createAt"`
	UpdateAt     string        `json:"updateAt"`
}

type PostReq struct {
	Pid        int    `json:"pid"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Content    string `json:"content"`
	Markdown   string `json:"markdown"`
	CategoryId int    `json:"categoryId"`
	UserId     int    `json:"userId"`
	Type       int    `json:"type"`
}

type SearchResp struct {
	Pid   int    `json:"pid"`
	Title string `json:"title"`
}

type PostRes struct {
	config.Viewer
	config.SystemConfig
	Article PostMore
}

type WritingRes struct {
	Title      string
	CdnURL     string
	Categories []Category
}

type PigeonholeRes struct {
	config.Viewer
	config.SystemConfig
	Categories []Category
	Lines      map[string][]Post
}
