package views

import (
	"errors"
	"goblog/common"
	"goblog/context"
	"goblog/service"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func (*HTMLApi) Category(w http.ResponseWriter, r *http.Request) {
	categoryTemplate := common.Template.Category

	path := r.URL.Path
	cIdStr := strings.TrimPrefix(path, "/c/")
	cId, err := strconv.Atoi(cIdStr)
	if err != nil {
		categoryTemplate.WriteError(w, errors.New("不识别此请求路径"))
		return
	}

	if err := r.ParseForm(); err != nil {
		log.Println("表单获取数据失败:", err)
		categoryTemplate.WriteError(w, err)
		return
	}
	pageStr := r.Form.Get("page")
	page := 1
	if pageStr != "" {
		page, _ = strconv.Atoi(pageStr)
	}

	pageSize := 10

	categoryResponse, err := service.GetPostByCategoryId(cId, page, pageSize)
	if err != nil {
		categoryTemplate.WriteError(w, err)
	}
	categoryTemplate.WriteData(w, categoryResponse)
}

func (*HTMLApi) CategoryNew(ctx *context.MsContext) {
	categoryTemplate := common.Template.Category

	cIdStr := ctx.GetPathVariable("id")
	cId, err := strconv.Atoi(cIdStr)
	if err != nil {
		categoryTemplate.WriteError(ctx.W, errors.New("不识别此请求路径"))
		return
	}

	if err := ctx.Request.ParseForm(); err != nil {
		log.Println("表单获取数据失败:", err)
		categoryTemplate.WriteError(ctx.W, err)
		return
	}
	pageStr := ctx.Request.Form.Get("page")
	page := 1
	if pageStr != "" {
		page, _ = strconv.Atoi(pageStr)
	}

	pageSize := 10

	categoryResponse, err := service.GetPostByCategoryId(cId, page, pageSize)
	if err != nil {
		categoryTemplate.WriteError(ctx.W, err)
	}
	categoryTemplate.WriteData(ctx.W, categoryResponse)
}
