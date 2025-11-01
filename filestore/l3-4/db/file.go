package db

import (
	mydb "filestore/db/mysql"
	"fmt"
)

func OnFileUploadFinished(filehash string, filename string,
	filesize int64, fileaddr string) bool {
	stmt, err := mydb.DBConn().Prepare(
		"insert ignore into tbl_file (`file_sha1`, `file_name`, `file_size`, " +
			"`file_addr`, `status`) values (?,?,?,?,1)")
	if err != nil {
		fmt.Println("Failed to prepare statement, err:", err)
		return false
	}
	defer stmt.Close()

	ret, err := stmt.Exec(filehash, filename, filesize, fileaddr)
	if err != nil {
		fmt.Println(err)
		return false
	}
	if rf, err := ret.RowsAffected(); err != nil {
		if rf <= 0 {
			fmt.Printf("File with hash:%s has been uploaded bofore", filehash)
		}
		return true
	}
	return false
}
