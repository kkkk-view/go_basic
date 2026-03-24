package main

import (
	"fmt"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db   *gorm.DB // 连接池
	once sync.Once
)

var (
	user   = "tester"
	pass   = "123456"
	host   = "localhost"
	port   = 3306
	dbName = "test"
)

func GetDB() *gorm.DB {
	once.Do(func() {
		DataSourceName := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", user, pass, host, port, dbName)
		var err error
		db, err = gorm.Open(mysql.Open(DataSourceName),
			&gorm.Config{PrepareStmt: true},
		)
		if err != nil {
			panic(err)
		}
	})
	return db
}

func CloseDB() {
	if db != nil {
		sqlDB, _ := db.DB()
		sqlDB.Close() // 关闭连接池
	}
}

// users
type User struct {
	Id       int
	Name     string
	Password string
}

func (User) TableName() string {
	return "login"
}

func GetPasswordByName(name string) (*User, error) {
	var user User
	err := GetDB().Select("id,password").Where("name=?", name).First(&user).Error
	if err != nil {
		err2 := fmt.Errorf("GetPasswordByName %w", err) //wrap
		return nil, err2
	}
	return &user, err
}
