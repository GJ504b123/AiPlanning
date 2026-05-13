// handler/handler.go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"test/service"
	"os"
	"io"
)

var taskService *service.TaskService


// handleUpload - 专门负责接收前端寄来的文件包裹
func HandleUpload(w http.ResponseWriter, r *http.Request) {
	// 1. 设置跨域头（和之前一样，允许前端访问）
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 2. 限制包裹大小：最大 10MB，太大的包裹我们拒收
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "文件太大了", http.StatusBadRequest)
		return
	}

	// 3. 从前端的 FormData 打包箱里，拿出贴了 "uploadFile" 标签的文件
	// 这必须和你前端 append("uploadFile", myFile) 的名字一模一样！
	file, header, err := r.FormFile("uploadFile")
	if err != nil {
		http.Error(w, "没找到文件，请检查标签名字", http.StatusBadRequest)
		return
	}
	defer file.Close() // 重点：处理完记得把包裹关上，不然会占用内存

	// 4. 在服务器（你的项目目录）建一个叫 "uploads" 的文件夹
	// os.ModePerm 意思是给这个文件夹最高权限
	os.MkdirAll("uploads", os.ModePerm)

	// 5. 准备空货架：在 uploads 文件夹里创建一个空白的新文件，名字和用户上传的一样
	filePath := "uploads/" + header.Filename
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "创建本地文件失败", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// 6. 疯狂灌水：把收到的 file 的内容，全部倒进我们刚建的空白 dst 文件里
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "保存文件失败", http.StatusInternalServerError)
		return
	}

	// 7. 办妥啦！给前端回信：告诉它文件现在的网络访问地址
	fileUrl := "http://localhost:8080/uploads/" + header.Filename
	w.Write([]byte(fileUrl)) // 我们直接把网址返回给前端
}


// SetTaskService - 设置任务服务实例
func SetTaskService(service *service.TaskService) {
	taskService = service
}

// HandleTasks - 处理任务列表请求
// 接收参数：响应写入器、请求
// 返回参数：无
// 功能：根据HTTP方法分发请求，获得任务列表或创建任务
func HandleTasks(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	setCORSHeaders(w, "GET, POST, OPTIONS")

	// 处理OPTIONS请求
	if r.Method == "OPTIONS" {
		// 1. 如果是OPTIONS请求，直接返回200 OK
		w.WriteHeader(http.StatusOK)
		return
	}

	// 根据HTTP方法分发请求
	switch r.Method {
	case "GET":
		// 2. 如果是GET请求，调用服务层获取所有任务，返回JSON
		handleGetAllTasks(w, r)
	case "POST":
		// 3. 如果是POST请求，调用服务层创建任务
		handleCreateTask(w, r)
	default:
		// 4. 如果方法不在GET、POST中，返回405 Method Not Allowed
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// HandleTaskById - 处理单个任务请求
func HandleTaskById(w http.ResponseWriter, r *http.Request) {
	// 设置4种响应头：GET, PUT, DELETE, OPTIONS
	setCORSHeaders(w, "GET, PUT, DELETE, OPTIONS")

	// 处理OPTIONS请求
	if r.Method == "OPTIONS" {
		// 1. 如果是OPTIONS请求，直接返回200 OK
		w.WriteHeader(http.StatusOK)
		return
	}

	// 提取任务ID，从URL路径中获取
	idStr := r.URL.Path[len("/api/tasks/"):]
	// 2. 调用strconv.Atoi函数，将字符串转换为整数
	id, err := strconv.Atoi(idStr)
	// 3. 如果转换失败，返回400 Bad Request
	if err != nil {
		http.Error(w, "无效的任务 ID", http.StatusBadRequest)
		return
	}

	// 根据HTTP方法分发请求，获得任务实例
	switch r.Method {
	case "GET":
		handleGetTaskById(w, r, id) // 调用服务层获取任务，返回JSON
	case "PUT":
		handleUpdateTask(w, r, id)
	case "DELETE":
		handleDeleteTask(w, r, id)
	default:
		// 4. 如果方法不在GET、PUT、DELETE中，返回405 Method Not Allowed
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
	}
}

// HandleTasksByStatus - 按状态处理任务请求
func HandleTasksByStatus(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	setCORSHeaders(w, "GET")

	// 只支持GET方法
	if r.Method != "GET" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 提取状态
	status := r.URL.Path[len("/api/tasks/status/"):]
	if status == "" {
		http.Error(w, "状态不能为空", http.StatusBadRequest)
		return
	}

	// 调用服务层获取任务
	tasks, err := taskService.GetTasksByStatus(status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 返回JSON
	json.NewEncoder(w).Encode(tasks)
}

// HandleTasksByPriority - 按优先级处理任务请求
func HandleTasksByPriority(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	setCORSHeaders(w, "GET")

	// 只支持GET方法
	if r.Method != "GET" {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 提取优先级
	priority := r.URL.Path[len("/api/tasks/priority/"):]
	if priority == "" {
		http.Error(w, "优先级不能为空", http.StatusBadRequest)
		return
	}

	// 调用服务层获取任务
	tasks, err := taskService.GetTasksByPriority(priority)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 返回JSON
	json.NewEncoder(w).Encode(tasks)
}

// 辅助函数：设置CORS头
func setCORSHeaders(w http.ResponseWriter, methods string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", methods)
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// handleGetAllTasks - 处理获取所有任务请求
func handleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := taskService.GetAllTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(tasks)
}

// handleCreateTask - 处理创建任务请求
func handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var taskData struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      string `json:"status"`
		Priority    string `json:"priority"`
	}

	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		http.Error(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	task, err := taskService.CreateTask(taskData.Name, taskData.Description, taskData.Status, taskData.Priority)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

// handleGetTaskById - 处理根据ID获取任务请求
func handleGetTaskById(w http.ResponseWriter, r *http.Request, id int) {
	task, err := taskService.GetTaskByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(task)
}

// handleUpdateTask - 处理更新任务请求
func handleUpdateTask(w http.ResponseWriter, r *http.Request, id int) {
	var taskData struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      string `json:"status"`
		Priority    string `json:"priority"`
	}

	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		http.Error(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	task, err := taskService.UpdateTask(id, taskData.Name, taskData.Description, taskData.Status, taskData.Priority)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(task)
}

// handleDeleteTask - 处理删除任务请求
func handleDeleteTask(w http.ResponseWriter, r *http.Request, id int) {
	err := taskService.DeleteTask(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
