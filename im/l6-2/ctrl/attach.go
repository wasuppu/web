package ctrl

import (
	"fmt"
	"im/utils"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

func init() {
	os.MkdirAll("./mnt", os.ModePerm)
}

func Upload(w http.ResponseWriter, r *http.Request) {
	UploadLocal(w, r)

}

func UploadLocal(w http.ResponseWriter, r *http.Request) {
	srcfile, head, err := r.FormFile("file")
	if err != nil {
		utils.RespFail(w, err.Error())
	}

	suffix := ".png"
	ofilename := head.Filename
	tmp := strings.Split(ofilename, ".")
	if len(tmp) > 1 {
		suffix = "." + tmp[len(tmp)-1]
	}

	filetype := r.FormValue("filetype")
	if len(filetype) > 0 {
		suffix = filetype
	}

	filename := fmt.Sprintf("%d%04d%s",
		time.Now().Unix(), rand.Int31(),
		suffix)
	dstfile, err := os.Create("./mnt/" + filename)
	if err != nil {
		utils.RespFail(w, err.Error())
		return
	}

	_, err = io.Copy(dstfile, srcfile)
	if err != nil {
		utils.RespFail(w, err.Error())
		return
	}

	url := "/mnt/" + filename
	utils.RespOk(w, url, "")
}

const (
	AccessKeyId     = "5p2RZKnrUanMuQw9"
	AccessKeySecret = "bsNmjU8Au08axedV40TRPCS5XIFAkK"
	EndPoint        = "oss-cn-shenzhen.aliyuncs.com"
	Bucket          = "winliondev"
)

func UploadOss(writer http.ResponseWriter,
	request *http.Request) {

	url := ""

	utils.RespOk(writer, url, "")
}
