package views

import (
	"goblog/config"
	"goblog/models"
	"log"
	"net/http"
	"path/filepath"
	"text/template"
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
	t := template.New("index.html")

	path := config.Cfg.System.CurrentDir

	home := filepath.Join(path, "template/home.html")
	header := filepath.Join(path, "template/layout/header.html")
	footer := filepath.Join(path, "template/layout/footer.html")
	personal := filepath.Join(path, "template/layout/personal.html")
	post := filepath.Join(path, "template/layout/post-list.html")
	pagination := filepath.Join(path, "template/layout/pagination.html")

	t.Funcs(template.FuncMap{"isODD": IsODD, "getNextName": GetNextName, "date": Date})

	t, err := t.ParseFiles(path+"/template/index.html", home, header, footer, personal, post, pagination)
	if err != nil {
		log.Println(err)
	}

	var categories = []models.Category{
		{
			Cid:  1,
			Name: "go",
		},
	}

	var posts = []models.PostMore{
		{
			Pid:          1,
			Title:        "go博客",
			Content:      "内容",
			UserName:     "用户",
			ViewCount:    123,
			CreateAt:     "2022-02-20",
			CategoryId:   1,
			CategoryName: "go",
			Type:         0,
		},
	}

	var hr = &models.HomeResponse{
		Viewer:     config.Cfg.Viewer,
		Categories: categories,
		Posts:      posts,
		Total:      1,
		Page:       1,
		Pages:      []int{1},
		PageEnd:    true,
	}

	t.Execute(w, hr)
}
