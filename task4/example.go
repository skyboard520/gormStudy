package task4

import (
	"fmt"

	"gorm.io/gorm"
)

// 题目2：关联查询
// - 基于上述博客系统的模型定义。
//
// - 要求 ：
//
// - 编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
// - 编写Go代码，使用Gorm查询评论数量最多的文章信息。
type User struct {
	Id    int
	Name  string
	Posts []Post
}

type Post struct {
	Id       int
	Title    string
	Content  string
	User     User
	UserId   int
	Comments []Comment
}
type Comment struct {
	Id      int
	Content string
	Post    Post
	PostId  int
}

func RunModel(db *gorm.DB) {
	db.AutoMigrate(&User{}, &Post{}, &Comment{})
	user := User{Name: "张三"}
	db.Create(&user)
	post := Post{Title: "张三的博客2", Content: "张三的博客内容2", UserId: 2}
	db.Create(&post)
	db.Create(&Comment{Content: "张三的博客评论111", PostId: 2})
	//编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
	user1 := User{}
	db.Preload("Posts").Preload("Posts.Comments").Find(&user1, 2)
	fmt.Println(user1.Name)
	for _, post := range user1.Posts {
		fmt.Println(post.Title, post.Content)
		for _, comment := range post.Comments {
			fmt.Println(comment.Content)
		}
	}

	//编写Go代码，使用Gorm查询评论数量最多的文章信息。
	var post1 Post
	db.Debug().Model(&post1).
		Select("posts.id, posts.title, posts.content").
		Joins("join comments on comments.post_id = posts.id").
		Group("posts.id").
		Order("count(comments.id) desc").
		Limit(1).
		Find(&post1)
	fmt.Println(post1.Id, post1.Title, post1.Content)

}
