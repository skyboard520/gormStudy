package task5

import "gorm.io/gorm"

//题目3：钩子函数
//- 继续使用博客系统的模型。
//
//- 要求 ：
//
//- 为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
//- 为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。

type User struct {
	Id      int
	Name    string
	PostNum int // 文章数量
	Posts   []Post
}

type Post struct {
	Id             int
	Title          string
	Content        string
	User           User
	UserId         int
	CommentsStatus string // 评论状态
	Comments       []Comment
}
type Comment struct {
	Id      int
	Content string
	Post    Post
	PostId  int
}

func (p *Post) AfterCreate(db *gorm.DB) (err error) {
	// 更新用户文章数量
	db.Debug().Model(&User{}).Where("id = ?", p.UserId).Update("post_num", gorm.Expr("post_num + ?", 1))
	return
}

func RunModel(db *gorm.DB) {
	db.AutoMigrate(&User{}, &Post{}, &Comment{})
	//- 为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
	post := Post{Title: "title", Content: "content", UserId: 2}
	db.Create(&post)

	posts := []Post{
		{Title: "title1", Content: "content1", UserId: 2},
		{Title: "title2", Content: "content2", UserId: 2},
	}
	db.Create(&posts)

	db.Create(&Comment{Content: "张三的博客评论111", PostId: 2})

	//为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。

	db.Delete(&Comment{Id: 11})
}

// 删除前保存postId
func (c *Comment) BeforeDelete(db *gorm.DB) (err error) {
	if c.PostId == 0 {
		var comment Comment
		if err := db.First(&comment, c.Id).Error; err != nil {
			return err
		}
		c.PostId = comment.PostId
	}
	return nil
}

func (c *Comment) AfterDelete(db *gorm.DB) (err error) {
	// 检查文章的评论数量
	var count int64
	db.Model(&Comment{}).Where("post_id = ?", c.PostId).Count(&count)
	if count == 0 {
		// 更新文章的评论状态
		db.Debug().Model(&Post{}).Where("id = ?", c.PostId).Update("comments_status", "无评论")
	}
	return
}

func (c *Comment) AfterCreate(db *gorm.DB) (err error) {
	// 检查文章的评论数量
	var count int64
	db.Model(&Comment{}).Where("post_id = ?", c.PostId).Count(&count)
	if count > 0 {
		// 更新文章的评论状态
		db.Debug().Model(&Post{}).Where("id = ?", c.PostId).Update("comments_status", "")
	}
	return
}
