package task3

import "gorm.io/gorm"

//进阶gorm
/**
题目1：模型定义
- 假设你要开发一个博客系统，有以下几个实体： User （用户）、 Post （文章）、 Comment （评论）。
- 要求 ：
- 使用Gorm定义 User 、 Post 和 Comment 模型，其中 User 与 Post 是一对多关系（一个用户可以发布多篇文章）， Post 与 Comment 也是一对多关系（一篇文章可以有多个评论）。
- 编写Go代码，使用Gorm创建这些模型对应的数据库表。
*/

type User struct {
	Id   int
	Name string
}

type Post struct {
	Id      int
	Title   string
	Content string
	User    User
	UserId  int
}

type Comment struct {
	Id      int
	Content string
	Post    Post
	PostId  int
}

func RunModel1(db *gorm.DB) {
	db.AutoMigrate(&User{}, &Post{}, &Comment{})
}

type UserA struct {
	Id    int
	Name  string
	Posts []PostA
}

type PostA struct {
	Id      int
	Title   string
	Content string
	UserAId int
}

func RunModel2(db *gorm.DB) {
	db.AutoMigrate(&UserA{}, &PostA{})
}
