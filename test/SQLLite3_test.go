package test

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestCreateDB(t *testing.T) {

	// 获取当前工作目录
	dir, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("当前工作路径:", dir)

	db, err := sql.Open("sqlite3", "example.db")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`create table if not exists t(id integer primary key);`)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_ = db.Close()
	}()
}
