// routes/routes.go
package routes

import (
	"fmt"
	"net/http"
	"test/controller"
	"test/handler"
	"test/service"
)

// 🔥 新增：CORS 跨域中间件（解决你所有跨域报错）
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 允许所有来源跨域
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 处理预检请求 OPTIONS
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// SetupRoutes - 设置HTTP路由
func SetupRoutes(taskService *service.TaskService) {
	handler.SetTaskService(taskService)

	// 所有路由 包裹 corsMiddleware 🔥
	http.HandleFunc("/api/tasks", corsMiddleware(handler.HandleTasks))
	http.HandleFunc("/api/tasks/", corsMiddleware(handler.HandleTaskById))
	http.HandleFunc("/api/tasks/status/", corsMiddleware(handler.HandleTasksByStatus))
	http.HandleFunc("/api/tasks/priority/", corsMiddleware(handler.HandleTasksByPriority))
	http.HandleFunc("/api/upload", corsMiddleware(handler.HandleUpload))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	http.Handle("/", http.FileServer(http.Dir("./frontend/build")))
	
	// 🔥 AI路由 也包裹跨域
	http.HandleFunc("/api/ai/generate-plan", corsMiddleware(controller.GenerateLearningPlan))
}

// StartServer - 启动HTTP服务器
func StartServer(port int) error {
	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}