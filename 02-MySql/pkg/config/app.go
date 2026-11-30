package config

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	db *gorm.DB
)

func Connect() {
	d, err := gorm.Open(
		"mysql",
		"pratim:Pratim@123@tcp(127.0.0.1:3306)/simplerest?charset=utf8&parseTime=true&loc=Local",
	)

	if err != nil {
		panic(err)
	}
	db = d

	fmt.Println("DB connected successfully!")
}

func GetDb() *gorm.DB {
	return db
}
