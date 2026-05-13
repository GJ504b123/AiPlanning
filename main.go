// main.go
package main

import (
	"fmt"
	"log"
	"test/dao"//dao是我自己文件夹下的dao包
	"test/db"
	"test/routes"
	"test/service"
	
)

var taskService *service.TaskService

func main() {
	// 1. 初始化数据库
	dbInstance, err := db.InitDB()//这是什么？dbInstance和err分别是数据库连接池实例和错误信息，后面方法成功与否返回不同结果
	//nil是什么？nil是一个空指针，表示没有错误发生
	if err != nil {
		log.Fatal("数据库初始化失败：", err)//Fatal方法会打印错误信息并退出程序，确保数据库连接成功
	}

	// 2. 创建DAO实例
	//go可以不声明，直接初始化吗？可以
	//dao实例就是一个拥有了数据库连接池的结构体实例，用于与数据库交互
	taskDAO := dao.NewTaskDAO(dbInstance)

	// 3. 初始化服务
	taskService = service.NewTaskService(taskDAO)

	// 4. 设置路由
	routes.SetupRoutes(taskService)

	// 5. 启动服务器
	port := 8080
	fmt.Printf("服务器启动在 http://localhost:%d\n", port)
	log.Fatal(routes.StartServer(port))
}
