// main.go - 任务管理系统后端主程序
// 功能：启动HTTP服务器，处理任务相关的API请求，实现任务的增删改查操作
package main

import (
	"database/sql"          // 数据库操作包
	"encoding/json"         // JSON编解码包
	"fmt"                   // 格式化输出包
	"log"                   // 日志包
	"net/http"              // HTTP服务器包
	"os"                    // 操作系统包，用于获取命令行参数
	"strconv"               // 字符串转换包

	"test/dao"              // 数据访问层，处理数据库操作
	"test/service"          // 业务逻辑层，处理核心业务逻辑

	_ "github.com/go-sql-driver/mysql" // MySQL驱动包，用于连接MySQL数据库
)

// taskService - 全局任务服务实例，用于处理任务相关的业务逻辑
var taskService *service.TaskService

// main - 主函数，程序的入口点
func main() {
	// 数据库连接字符串，格式：用户名:密码@tcp(主机:端口)/数据库名?参数
	// 注意：这里需要修改为你的MySQL密码
	dsn := "root:123456@tcp(127.0.0.1:3306)/go_forum?charset=utf8mb4"

	// 打开数据库连接，返回数据库连接对象和可能的错误
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		// 如果连接失败，记录错误并退出程序
		log.Fatal("连接失败：", err)
	}

	// 测试数据库连接是否正常
	err = db.Ping()
	if err != nil {
		// 如果连接不通，记录错误并退出程序
		log.Fatal("数据库不通：", err)
	}

	// 创建任务表（如果不存在）
	createTaskTable(db)

	// 初始化各个层：
	// 1. 创建TaskDAO实例，负责数据库操作
	taskDAO := dao.NewTaskDAO(db)
	// 2. 创建TaskService实例，负责业务逻辑处理
	taskService = service.NewTaskService(taskDAO)

	// 检查是否需要运行测试模式
	// 如果命令行参数中包含"--test"，则运行测试模式
	if len(os.Args) > 1 && os.Args[1] == "--test" {
		runTestMode(taskService)
		return // 测试完成后退出程序
	}

	// 设置HTTP路由，将不同的URL请求映射到对应的处理函数
	setupRoutes()

	// 启动HTTP服务器
	port := 8080 // 服务器端口
	fmt.Printf("服务器启动在 http://localhost:%d\n", port)
	// 监听指定端口，启动服务器
	// log.Fatal会在服务器停止时记录错误并退出程序
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}

// setupRoutes - 设置HTTP路由
func setupRoutes() {
	// 处理任务列表相关的请求（GET和POST）
	http.HandleFunc("/api/tasks", handleTasks)
	// 处理单个任务相关的请求（GET、PUT、DELETE）
	http.HandleFunc("/api/tasks/", handleTaskById)
	// 处理按状态查询任务的请求
	http.HandleFunc("/api/tasks/status/", handleTasksByStatus)
	// 处理按优先级查询任务的请求
	http.HandleFunc("/api/tasks/priority/", handleTasksByPriority)
	// 前端静态文件服务，用于提供HTML、CSS、JavaScript等文件
	http.Handle("/", http.FileServer(http.Dir("./frontend/build")))
}

// handleTasks - 处理任务列表请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
func handleTasks(w http.ResponseWriter, r *http.Request) {
	// 设置响应头，指定返回数据为JSON格式
	w.Header().Set("Content-Type", "application/json")
	// 设置CORS（跨域资源共享）头，允许所有域名访问
	w.Header().Set("Access-Control-Allow-Origin", "*")
	// 设置允许的HTTP方法
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	// 设置允许的请求头
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// 处理OPTIONS请求（预检请求）
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK) // 返回200 OK
		return
	}

	// 根据HTTP方法分发请求
	switch r.Method {
	case "GET":
		// 处理获取所有任务的请求
		handleGetAllTasks(w, r)
	case "POST":
		// 处理创建任务的请求
		handleCreateTask(w, r)
	default:
		// 处理不支持的HTTP方法
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// handleTaskById - 处理单个任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
func handleTaskById(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// 处理OPTIONS请求
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 从URL路径中提取任务ID
	// 例如：/api/tasks/123，提取出"123"
	idStr := r.URL.Path[len("/api/tasks/"):]
	// 将字符串转换为整数
	id, err := strconv.Atoi(idStr)
	if err != nil {
		// 如果转换失败，返回400错误
		http.Error(w, "无效的任务 ID", http.StatusBadRequest)
		return
	}

	// 根据HTTP方法分发请求
	switch r.Method {
	case "GET":
		// 处理根据ID获取任务的请求
		handleGetTaskById(w, r, id)
	case "PUT":
		// 处理更新任务的请求
		handleUpdateTask(w, r, id)
	case "DELETE":
		// 处理删除任务的请求
		handleDeleteTask(w, r, id)
	default:
		// 处理不支持的HTTP方法
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// handleTasksByStatus - 按状态处理任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
func handleTasksByStatus(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// 只支持GET方法
	if r.Method != "GET" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 从URL路径中提取状态
	// 例如：/api/tasks/status/待处理，提取出"待处理"
	status := r.URL.Path[len("/api/tasks/status/"):]
	if status == "" {
		// 如果状态为空，返回400错误
		http.Error(w, "状态不能为空", http.StatusBadRequest)
		return
	}

	// 调用服务层方法，根据状态获取任务
	tasks, err := taskService.GetTasksByStatus(status)
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 将任务列表编码为JSON并返回
	json.NewEncoder(w).Encode(tasks)
}

// handleTasksByPriority - 按优先级处理任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
func handleTasksByPriority(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// 只支持GET方法
	if r.Method != "GET" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 从URL路径中提取优先级
	// 例如：/api/tasks/priority/高，提取出"高"
	priority := r.URL.Path[len("/api/tasks/priority/"):]
	if priority == "" {
		// 如果优先级为空，返回400错误
		http.Error(w, "优先级不能为空", http.StatusBadRequest)
		return
	}

	// 调用服务层方法，根据优先级获取任务
	tasks, err := taskService.GetTasksByPriority(priority)
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 将任务列表编码为JSON并返回
	json.NewEncoder(w).Encode(tasks)
}

// handleGetAllTasks - 处理获取所有任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
func handleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	// 调用服务层方法，获取所有任务
	tasks, err := taskService.GetAllTasks()
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 将任务列表编码为JSON并返回
	json.NewEncoder(w).Encode(tasks)
}

// handleGetTaskById - 处理根据ID获取任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
// - id: int，任务ID
func handleGetTaskById(w http.ResponseWriter, r *http.Request, id int) {
	// 调用服务层方法，根据ID获取任务
	task, err := taskService.GetTaskByID(id)
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 将任务编码为JSON并返回
	json.NewEncoder(w).Encode(task)
}

// handleCreateTask - 处理创建任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
func handleCreateTask(w http.ResponseWriter, r *http.Request) {
	// 定义一个结构体，用于解析请求体中的JSON数据
	var taskData struct {
		Name        string `json:"name"`        // 任务名称
		Description string `json:"description"` // 任务描述
		Status      string `json:"status"`      // 任务状态
		Priority    string `json:"priority"`    // 任务优先级
	}

	// 解析请求体中的JSON数据到taskData结构体
	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		// 如果解析失败，返回400错误
		http.Error(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	// 调用服务层方法，创建任务
	task, err := taskService.CreateTask(taskData.Name, taskData.Description, taskData.Status, taskData.Priority)
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 设置响应状态码为201 Created
	w.WriteHeader(http.StatusCreated)
	// 将创建的任务编码为JSON并返回
	json.NewEncoder(w).Encode(task)
}

// handleUpdateTask - 处理更新任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
// - id: int，任务ID
func handleUpdateTask(w http.ResponseWriter, r *http.Request, id int) {
	// 定义一个结构体，用于解析请求体中的JSON数据
	var taskData struct {
		Name        string `json:"name"`        // 任务名称
		Description string `json:"description"` // 任务描述
		Status      string `json:"status"`      // 任务状态
		Priority    string `json:"priority"`    // 任务优先级
	}

	// 解析请求体中的JSON数据到taskData结构体
	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		// 如果解析失败，返回400错误
		http.Error(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	// 调用服务层方法，更新任务
	task, err := taskService.UpdateTask(id, taskData.Name, taskData.Description, taskData.Status, taskData.Priority)
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 将更新后的任务编码为JSON并返回
	json.NewEncoder(w).Encode(task)
}

// handleDeleteTask - 处理删除任务请求
// 参数：
// - w: http.ResponseWriter，用于向客户端返回响应
// - r: *http.Request，包含客户端的请求信息
// - id: int，任务ID
func handleDeleteTask(w http.ResponseWriter, r *http.Request, id int) {
	// 调用服务层方法，删除任务
	err := taskService.DeleteTask(id)
	if err != nil {
		// 如果发生错误，返回500错误
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 设置响应状态码为204 No Content
	w.WriteHeader(http.StatusNoContent)
}

// runTestMode - 运行测试模式，测试任务管理系统的功能
// 参数：
// - taskService: *service.TaskService，任务服务实例
func runTestMode(taskService *service.TaskService) {
	fmt.Println("===== 测试模式 =====")

	// 测试创建任务
	fmt.Println("1. 测试创建任务")
	task, err := taskService.CreateTask("测试任务", "这是一个测试任务", "待处理", "高")
	if err != nil {
		fmt.Printf("创建任务失败: %v\n", err)
		return
	}
	fmt.Printf("任务创建成功，ID: %d\n", task.ID)

	// 测试查询所有任务
	fmt.Println("\n2. 测试查询所有任务")
	tasks, err := taskService.GetAllTasks()
	if err != nil {
		fmt.Printf("获取任务列表失败: %v\n", err)
		return
	}
	for _, t := range tasks {
		fmt.Printf("ID: %d, 名称: %s, 状态: %s, 优先级: %s\n", t.ID, t.Name, t.Status, t.Priority)
	}

	// 测试根据ID查询任务
	fmt.Printf("\n3. 测试根据ID查询任务 (ID: %d)\n", task.ID)
	taskByID, err := taskService.GetTaskByID(task.ID)
	if err != nil {
		fmt.Printf("获取任务失败: %v\n", err)
		return
	}
	fmt.Printf("ID: %d, 名称: %s, 状态: %s, 优先级: %s\n", taskByID.ID, taskByID.Name, taskByID.Status, taskByID.Priority)

	// 测试更新任务
	fmt.Println("\n4. 测试更新任务")
	updatedTask, err := taskService.UpdateTask(task.ID, "更新后的测试任务", "这是一个更新后的测试任务", "进行中", "中")
	if err != nil {
		fmt.Printf("更新任务失败: %v\n", err)
		return
	}
	fmt.Printf("任务更新成功，ID: %d, 名称: %s, 状态: %s, 优先级: %s\n", updatedTask.ID, updatedTask.Name, updatedTask.Status, updatedTask.Priority)

	// 测试根据状态查询任务
	fmt.Println("\n5. 测试根据状态查询任务 (状态: 进行中)")
	tasksByStatus, err := taskService.GetTasksByStatus("进行中")
	if err != nil {
		fmt.Printf("获取任务列表失败: %v\n", err)
		return
	}
	for _, t := range tasksByStatus {
		fmt.Printf("ID: %d, 名称: %s, 状态: %s, 优先级: %s\n", t.ID, t.Name, t.Status, t.Priority)
	}

	// 测试根据优先级查询任务
	fmt.Println("\n6. 测试根据优先级查询任务 (优先级: 中)")
	tasksByPriority, err := taskService.GetTasksByPriority("中")
	if err != nil {
		fmt.Printf("获取任务列表失败: %v\n", err)
		return
	}
	for _, t := range tasksByPriority {
		fmt.Printf("ID: %d, 名称: %s, 状态: %s, 优先级: %s\n", t.ID, t.Name, t.Status, t.Priority)
	}

	// 测试删除任务
	fmt.Printf("\n7. 测试删除任务 (ID: %d)\n", task.ID)
	err = taskService.DeleteTask(task.ID)
	if err != nil {
		fmt.Printf("删除任务失败: %v\n", err)
		return
	}
	fmt.Println("任务删除成功")

	// 测试删除后查询所有任务
	fmt.Println("\n8. 测试删除后查询所有任务")
	tasksAfterDelete, err := taskService.GetAllTasks()
	if err != nil {
		fmt.Printf("获取任务列表失败: %v\n", err)
		return
	}
	if len(tasksAfterDelete) == 0 {
		fmt.Println("没有任务")
	} else {
		for _, t := range tasksAfterDelete {
			fmt.Printf("ID: %d, 名称: %s, 状态: %s, 优先级: %s\n", t.ID, t.Name, t.Status, t.Priority)
		}
	}

	fmt.Println("\n===== 测试完成 =====")
}

// createTaskTable - 创建任务表
// 参数：
// - db: *sql.DB，数据库连接对象
func createTaskTable(db *sql.DB) {
	// SQL语句，创建tasks表
	query := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INT PRIMARY KEY AUTO_INCREMENT,         -- 任务ID，自增主键
		name VARCHAR(255) NOT NULL,                -- 任务名称，不能为空
		description TEXT,                          -- 任务描述，文本类型
		status VARCHAR(50) NOT NULL,               -- 任务状态，不能为空
		priority VARCHAR(50) NOT NULL,             -- 任务优先级，不能为空
		created_at DATETIME NOT NULL               -- 创建时间，不能为空
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;     -- 使用InnoDB引擎，utf8mb4字符集
	`

	// 执行SQL语句
	_, err := db.Exec(query)
	if err != nil {
		// 如果执行失败，记录错误并退出程序
		log.Fatal("创建任务表失败：", err)
	}

	fmt.Println("✅ 任务表创建成功！")
}

// printMenu - 打印命令行菜单（用于命令行版本，当前HTTP版本未使用）
func printMenu() {
	fmt.Println("\n===== 任务管理系统 =====")
	fmt.Println("1. 创建任务")
	fmt.Println("2. 根据ID查询任务")
	fmt.Println("3. 查询所有任务")
	fmt.Println("4. 根据状态查询任务")
	fmt.Println("5. 根据优先级查询任务")
	fmt.Println("6. 更新任务")
	fmt.Println("7. 删除任务")
	fmt.Println("8. 退出系统")
	fmt.Print("请输入选择：")
}
