package task1

import "gorm.io/gorm"

//SQL语句练习
/**
题目1：基本CRUD操作
- 假设有一个名为 students 的表，包含字段 id （主键，自增）、 name （学生姓名，字符串类型）、 age （学生年龄，整数类型）、 grade （学生年级，字符串类型）。

- 要求 ：

- 编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"。
- 编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。
- 编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
- 编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
*/

type Student struct {
	Id    int
	Name  string
	Age   int
	Grade string
}

func RunStudent(db *gorm.DB) {
	err := db.AutoMigrate(&Student{})
	if err != nil {
		return
	}
	//1 编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"。
	db.Create(&Student{Name: "张三", Age: 20, Grade: "三年级"})

	students := []Student{
		{Name: "张一一", Age: 20, Grade: "三年级"},
		{Name: "李四", Age: 25, Grade: "四年级"},
	}
	db.Create(&students)
	//2 编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。
	db.Debug().Where("age > ?", 18).Find(&Student{})

	//3 编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
	db.Model(&Student{}).Where("name = ?", "张三").Update("grade", "四年级")

	//4 编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
	db.Create(&Student{Name: "zzzz", Age: 10, Grade: "三年级"})
	db.Debug().Where("age < ?", 15).Delete(&Student{})
}

/*
*
题目2：事务语句
- 假设有两个表： accounts 表（包含字段 id 主键， balance 账户余额）和
transactions 表（包含字段 id 主键， from_account_id 转出账户ID， to_account_id 转入账户ID， amount 转账金额）。

- 要求 ：

- 编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。在事务中，需要先检查账户 A 的余额是否足够，
如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务。
*/
type Account struct {
	Id      int
	Name    string
	Balance float64
}

type Transaction struct {
	Id            int
	FromAccountId int
	ToAccountId   int
	Amount        float64
}

func RunTransaction(db *gorm.DB) {
	err := db.AutoMigrate(&Account{}, &Transaction{})
	if err != nil {
		return
	}
	//1 创建账户
	db.Create(&Account{Name: "张三", Balance: 500})
	db.Create(&Account{Name: "李四", Balance: 800})

	//2 编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。在事务中，需要先检查账户 A 的余额是否足够，
	//如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务
	err = db.Transaction(func(tx *gorm.DB) error {
		var accountA Account
		tx.Where("name = ?", "张三").First(&accountA)
		if accountA.Balance < 100 {
			return tx.Rollback().Error
		}
		var accountB Account
		tx.Where("name = ?", "李四").First(&accountB)
		tx.Model(&Account{}).Where("name = ?", "张三").Update("balance", accountA.Balance-100)
		tx.Model(&Account{}).Where("name = ?", "李四").Update("balance", accountB.Balance+100)
		tx.Create(&Transaction{FromAccountId: accountA.Id, ToAccountId: accountB.Id, Amount: 100})
		return tx.Commit().Error
	})
	if err != nil {
		return
	}
}
