package service

import (
	"fmt"
	"im/model"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-xorm/xorm"
)

var DBEngine *xorm.Engine

func init() {
	drivername := "mysql"
	dsName := "admin:admin@(127.0.0.1:3306)/chat?charset=utf8"
	var err error
	DBEngine, err = xorm.NewEngine(drivername, dsName)
	if err != nil {
		log.Fatal(err.Error())
	}

	DBEngine.ShowSQL(true)
	DBEngine.SetMaxOpenConns(2)

	DBEngine.Sync2(new(model.User), new(model.Contact), new(model.Community))

	fmt.Println("init data base ok")
}
