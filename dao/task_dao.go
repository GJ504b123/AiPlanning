package dao

//系统与数据库之间的"翻译官"，负责将业务逻辑转化为数据库操作，再将数据库结果转化为业务可用的数据结构
//1. 导入database/sql包，用于与数据库交互的函数
//2. 导入model包，用于导入Task结构体
//3. 导入time包，用于处理时间相关操作
import (
	"database/sql"
	"test/model"
	"time"
)

// 4. 定义任务数据访问对象结构体
type TaskDAO struct {
	//大写代表导出，其他包可以访问DB字段（如service包）
	// 小写代表不导出，只能在当前包外部访问
	// DB 是一个用于存储数据库连接池的字段，使用*sql.DB 指针类型是为了高效共享连接池、避免复制开销
	//只传指针，高效（只传地址，不传量大的数据；可以使得多个地方的操作共享一个连接池）
	DB *sql.DB
}

// 5. TaskDAO 创建DAO实例,构造函数
//传入数据库连接池指针，创建TaskDao 实例，返回TaskDAO实例指针
//封装思想
func NewTaskDAO(db *sql.DB) *TaskDAO {
	return &TaskDAO{DB: db}
}

// Create 创建任务
// 输入：任务指针
// 输出：错误指针
// 接收者：TaskDAO实例指针，使得方法绑定到了TaskDAO连接池里，可以修改原对象
func (dao *TaskDAO) Create(task *model.Task) error {
	// 1. 构建SQL查询语句
	query := `INSERT INTO tasks (name, description, status, priority, created_at) VALUES (?, ?, ?, ?, ?)`
	// 2. 执行SQL查询语句
	result, err := dao.DB.Exec(query, task.Name, task.Description, task.Status, task.Priority, task.CreatedAt)
	// 3. 如果执行失败，返回错误
	if err != nil {
		return err
	}
	// 4. 获取插入的ID，赋值给任务的ID字段
	id, err := result.LastInsertId()
	// 5. 如果获取失败，返回错误
	if err != nil {
		return err
	}
	// 6. 获取插入的ID，赋值给任务的ID字段
	task.ID = int(id)
	// 7. 返回任务的ID字段
	return nil
}

// 7. 定义任务数据访问对象方法，用于与数据库交互
func (dao *TaskDAO) GetByID(id int) (*model.Task, error) {
	query := `SELECT id, name, description, status, priority, created_at FROM tasks WHERE id = ?`
	row := dao.DB.QueryRow(query, id)

	var task model.Task
	var createdAt []byte
	err := row.Scan(&task.ID, &task.Name, &task.Description, &task.Status, &task.Priority, &createdAt)
	if err != nil {
		return nil, err
	}

	// 解析时间字符串
	task.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(createdAt))
	if err != nil {
		return nil, err
	}

	return &task, nil
}

//  定义任务数据访问对象方法，用于与数据库交互
func (dao *TaskDAO) GetAll() ([]*model.Task, error) {
	// 1. 构建SQL查询语句
	query := `SELECT id, name, description, status, priority, created_at FROM tasks`
	// 2. 执行SQL查询语句
	rows, err := dao.DB.Query(query)
	// 3. 如果执行失败，返回错误
	if err != nil {
		return nil, err
	}
	// 4. 关闭查询结果集
	defer rows.Close()
	// 5. 声明一个切片，用于存储查询结果中的任务数据
	var tasks []*model.Task
	// 6. 遍历查询结果集，将每个任务数据转换为Task结构体
	for rows.Next() {
		// 7. 声明一个Task结构体变量，用于存储当前任务数据
		var task model.Task
		// 8. 从查询结果集中扫描当前任务数据
		var createdAt []byte
		err := rows.Scan(&task.ID, &task.Name, &task.Description, &task.Status, &task.Priority, &createdAt)
		// 9. 如果扫描失败，返回错误
		if err != nil {
			return nil, err
		}

		// 解析时间字符串，赋值给任务的CreatedAt字段
		task.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(createdAt))
		if err != nil {
			return nil, err
		}
		// 10. 将当前任务数据添加到切片中
		tasks = append(tasks, &task)
	}
	// 11. 返回任务数据切片
	return tasks, nil
}

// 9. 定义任务数据访问对象方法，用于与数据库交互
func (dao *TaskDAO) GetByStatus(status string) ([]*model.Task, error) {
	query := `SELECT id, name, description, status, priority, created_at FROM tasks WHERE status = ?`
	rows, err := dao.DB.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*model.Task
	for rows.Next() {
		var task model.Task
		var createdAt []byte
		err := rows.Scan(&task.ID, &task.Name, &task.Description, &task.Status, &task.Priority, &createdAt)
		if err != nil {
			return nil, err
		}

		// 解析时间字符串
		task.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(createdAt))
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, &task)
	}

	return tasks, nil
}

// 10. 定义任务数据访问对象方法，用于与数据库交互
func (dao *TaskDAO) GetByPriority(priority string) ([]*model.Task, error) {
	query := `SELECT id, name, description, status, priority, created_at FROM tasks WHERE priority = ?`
	rows, err := dao.DB.Query(query, priority)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*model.Task
	for rows.Next() {
		var task model.Task
		var createdAt []byte
		err := rows.Scan(&task.ID, &task.Name, &task.Description, &task.Status, &task.Priority, &createdAt)
		if err != nil {
			return nil, err
		}

		// 解析时间字符串
		task.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(createdAt))
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, &task)
	}

	return tasks, nil
}

// 11. 定义任务数据访问对象方法，用于与数据库交互
func (dao *TaskDAO) Update(task *model.Task) error {
	query := `UPDATE tasks SET name = ?, description = ?, status = ?, priority = ? WHERE id = ?`
	_, err := dao.DB.Exec(query, task.Name, task.Description, task.Status, task.Priority, task.ID)
	return err
}

// Delete 删除任务
func (dao *TaskDAO) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = ?`
	_, err := dao.DB.Exec(query, id)
	return err
}
