package model
//1. 导入time包，用于处理时间相关操作
import (
	"time"
)

// Task 任务数据结构
type Task struct {
	ID          int       `json:"id"` 
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`	
	CreatedAt   time.Time `json:"created_at"`
}
