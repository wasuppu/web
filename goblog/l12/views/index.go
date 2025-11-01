package views

import (
	"goblog/common"
	"goblog/service"
	"log"
	"net/http"
	"time"
)

func IsODD(num int) bool {
	return num%2 == 0
}

func GetNextName(strs []string, index int) string {
	return strs[index+1]
}

func Date(layout string) string {
	return time.Now().Format(layout)
}

func (*HTMLApi) Index(w http.ResponseWriter, r *http.Request) {
	index := common.Template.Index

	hr, err := service.GetAllIndexInfo()
	if err != nil {
		log.Println("首页获取数据出错:", err)
		index.WriteError(w, err)
	}

	index.WriteData(w, hr)
}
