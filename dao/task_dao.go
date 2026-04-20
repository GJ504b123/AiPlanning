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
	// DB 是一个用于存储数据库连接池的字段，使用*sql.DB 指针类型是为了高效共享连接池、避免复制开销
	DB *sql.DB
}

// 5. TaskDAO 创建DAO实例,构造函数
//db小写代表是局部变量，DB则是代表可以被同一包其他方法访问
func NewTaskDAO(db *sql.DB) *TaskDAO {
	return &TaskDAO{DB: db}
}

// 6. Create 创建任务
func (dao *TaskDAO) Create(task *model.Task) error {
	query := `INSERT INTO tasks (name, description, status, priority, created_at) VALUES (?, ?, ?, ?, ?)`
	result, err := dao.DB.Exec(query, task.Name, task.Description, task.Status, task.Priority, task.CreatedAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	task.ID = int(id)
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

// 8. 定义任务数据访问对象方法，用于与数据库交互
func (dao *TaskDAO) GetAll() ([]*model.Task, error) {
	query := `SELECT id, name, description, status, priority, created_at FROM tasks`
	rows, err := dao.DB.Query(query)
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
