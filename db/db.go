package db

import (
    "database/sql"
    "fmt"
    _ "github.com/go-sql-driver/mysql"//导入mysql驱动包，用于连接mysql数据库
)

// InitDB - 初始化数据库连接
//返回值 2 个：*sql.DB数据库连接池实例，error错误信息
//成功了返回数据库连接池实例和nil，失败了nil和错误信息（永远是数据在前，错误在后）
func InitDB() (*sql.DB, error) {
	//用户名:密码@tcp(主机:端口)/数据库名?特殊字符集
    //dsn是什么？dsn是数据库连接字符串，包含了数据库连接的所有必要信息
    dsn := "root:123456@tcp(127.0.0.1:3306)/go_forum?charset=utf8mb4"

	// sql.Open(驱动名称，DSN字符串) ：Go 标准库 database/sql 包中的函数，用于创建数据库连接池
    db, err := sql.Open("mysql", dsn)
    //err是错误信息，nil是一个空指针，表示没有错误发生
    if err != nil {
        return nil, fmt.Errorf("连接失败：%w", err)//无效连接nil + 错误信息1
    }
    // 创建任务表
    //先执行 createTaskTable(db)，把结果存到 err 里；然后判断这个 err 是不是非空，即建表是否成功
    if err := createTaskTable(db); err != nil {
        return nil, fmt.Errorf("创建任务表失败：%w", err)//无效连接nil + 错误信息2
    }

    return db, nil//有效连接 + 无错误信息
}

// createTaskTable - 创建任务表
//返回值：error错误信息
func createTaskTable(db *sql.DB) error {
    query := `
    CREATE TABLE IF NOT EXISTS tasks (
        id INT PRIMARY KEY AUTO_INCREMENT,
        name VARCHAR(255) NOT NULL,
        description TEXT,
        status VARCHAR(50) NOT NULL,
        priority VARCHAR(50) NOT NULL,
        created_at DATETIME NOT NULL
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
    `
    // 它是执行无查询结果的 SQL 语句（建表、新增、删除、修改），固定返回 2 个值：
    //第 1 个值：sql.Result（执行结果，比如建表成功、插入了几行，咱们建表根本用不上）
// 第 2 个值：error（错误信息，这是我们唯一关心的）
    // -是空白标识符，我知道这里有个返回值，但我不需要它，直接丢掉！
    _, err := db.Exec(query)
    if err != nil {
        return err
    }

    fmt.Println("✅ 任务表创建成功！")
    return nil//nil 是 Go 语言内置的通用空值标记，意思就是：这个东西是空的、不存在的、没值的
}