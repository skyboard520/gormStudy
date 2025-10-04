package main

import (
	"gormStudy/task5"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/gorm?charset=utf8mb4&parseTime=True&loc=Local"))
	if err != nil {
		panic(err)
	}
	//SQL语句练习
	//task1.RunStudent(db)
	//task1.RunTransaction(db)
	//Sqlx入门
	//task2.RunEmployee(db)
	//task2.RunBook(db)
	//进阶gorm
	//task3.RunModel1(db)
	//task3.RunModel2(db)
	//task4.RunModel(db)
	task5.RunModel(db)
}
