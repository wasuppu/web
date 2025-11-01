package args

import (
	"fmt"
	"time"
)

type PageArg struct {
	Pagefrom int       `json:"pagefrom" form:"pagefrom"`
	Pagesize int       `json:"pagesize" form:"pagesize"`
	Kword    string    `json:"kword" form:"kword"`
	Asc      string    `json:"asc" form:"asc"`
	Desc     string    `json:"desc" form:"desc"`
	Name     string    `json:"name" form:"name"`
	Userid   int64     `json:"userid" form:"userid"`
	Dstid    int64     `json:"dstid" form:"dstid"`
	Datefrom time.Time `json:"datafrom" form:"datafrom"`
	Dateto   time.Time `json:"dateto" form:"dateto"`
	Total    int64     `json:"total" form:"total"`
}

func (p *PageArg) GetPageSize() int {
	if p.Pagesize == 0 {
		return 100
	} else {
		return p.Pagesize
	}

}
func (p *PageArg) GetPageFrom() int {
	if p.Pagefrom < 0 {
		return 0
	} else {
		return p.Pagefrom
	}
}

func (p *PageArg) GetOrderBy() string {
	if len(p.Asc) > 0 {
		return fmt.Sprintf(" %s asc", p.Asc)
	} else if len(p.Desc) > 0 {
		return fmt.Sprintf(" %s desc", p.Desc)
	} else {
		return ""
	}
}
