package task2

import (
	"fmt"
	"gorm.io/gorm"
)

//Sqlx入门
/**
目1：使用SQL扩展库进行查询
- 假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
- 要求 ：
- 编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
- 编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中
*/

type Employee struct {
	Id         int
	Name       string
	Department string
	Salary     float64
}

func RunEmployee(db *gorm.DB) {
	db.AutoMigrate(&Employee{})
	/*employeeArr := []Employee{
		{Id: 1, Name: "张三", Department: "技术部", Salary: 5000},
		{Id: 2, Name: "李四", Department: "销售部", Salary: 4000},
		{Id: 3, Name: "王五", Department: "技术部", Salary: 6000},
		{Id: 4, Name: "赵六", Department: "财务部", Salary: 3000},
		{Id: 5, Name: "孙七", Department: "技术部", Salary: 7000},
	}
	if err := db.Create(&employeeArr).Error; err != nil {
		panic(err)
		return
	}*/

	//使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中
	var employees []Employee
	if err := db.Select("id", "name", "department", "salary").Table("employees").Where("department = ?", "技术部").Scan(&employees).Error; err != nil {
		panic(err)
		return
	}
	for _, employee := range employees {
		fmt.Println(employee.Id, employee.Name, employee.Department, employee.Salary)
	}

	//使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中
	var employee Employee
	db.Select("id", "name", "department", "salary").Table("employees").Order("salary DESC").Limit(1).Scan(&employee)
	fmt.Println(employee.Id, employee.Name, employee.Department, employee.Salary)
}

/**
题目2：实现类型安全映射
- 假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。

- 要求 ：

- 定义一个 Book 结构体，包含与 books 表对应的字段。
- 编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。
*/

type Book struct {
	Id     int
	Title  string
	Author string
	Price  float64
}

func RunBook(db *gorm.DB) {
	db.AutoMigrate(&Book{})
	bookArr := []Book{
		{Id: 1, Title: "《Go语言基础》", Author: "小王子", Price: 49.9},
		{Id: 2, Title: "《Go语言进阶》", Author: "小王子", Price: 69.9},
		{Id: 3, Title: "《Go语言实战》", Author: "小王子", Price: 89.9},
		{Id: 4, Title: "《Go语言微服务》", Author: "小王子", Price: 99.9},
	}
	if err := db.Create(&bookArr).Error; err != nil {
		panic(err)
		return
	}

	var books []Book
	db.Select("id", "title", "author", "price").Table("books").Where("price > ?", 50).Scan(&books)
	for _, book := range books {
		fmt.Println(book.Id, book.Title, book.Author, book.Price)
	}

}
