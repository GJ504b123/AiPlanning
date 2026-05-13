package service

import (
	"test/dao"
	"test/model"
	"time"
)

//定义 TaskService 任务服务
type TaskService struct {
	TaskDAO *dao.TaskDAO
}

// NewTaskService 创建任务服务实例,构造函数
//传入任务数据访问对象指针，创建TaskService 实例，返回TaskService实例指针
//封装思想
func NewTaskService(taskDAO *dao.TaskDAO) *TaskService {
	return &TaskService{TaskDAO: taskDAO}
}

// CreateTask 创建任务
//接收参数：任务名称、描述、状态、优先级
//返回参数：创建的任务实例、错误
func (s *TaskService) CreateTask(name, description, status, priority string) (*model.Task, error) {
	// 1. 创建一个Task结构体实例，用于存储任务数据，&model.Task是Task结构体的指针类型
	task := &model.Task{
		Name:        name, 
		Description: description,
		Status:      status,
		Priority:    priority,
		CreatedAt:   time.Now(),
	}

	err := s.TaskDAO.Create(task)// 2. 调用任务数据访问对象的Create方法，创建任务
	if err != nil {
		// 3. 如果创建失败，返回错误
		return nil, err
	}
	// 4. 如果创建成功，返回任务实例，nil是错误值
	return task, nil
}

// GetTaskByID 根据ID获取任务
func (s *TaskService) GetTaskByID(id int) (*model.Task, error) {
	return s.TaskDAO.GetByID(id)
}

// GetAllTasks 获取所有任务
func (s *TaskService) GetAllTasks() ([]*model.Task, error) {
	return s.TaskDAO.GetAll()
}

// GetTasksByStatus 根据状态获取任务
func (s *TaskService) GetTasksByStatus(status string) ([]*model.Task, error) {
	return s.TaskDAO.GetByStatus(status)
}

// GetTasksByPriority 根据优先级获取任务
func (s *TaskService) GetTasksByPriority(priority string) ([]*model.Task, error) {
	return s.TaskDAO.GetByPriority(priority)
}

// UpdateTask 更新任务
//接收参数：任务ID、任务名称、描述、状态、优先级
//返回参数：更新后的任务实例、错误
//更新其实是全覆盖更新
func (s *TaskService) UpdateTask(id int, name, description, status, priority string) (*model.Task, error) {
	// 1. 调用任务数据访问对象的GetByID方法，根据任务ID获取任务实例
	task, err := s.TaskDAO.GetByID(id)
	// 2. 如果获取失败，返回错误
	if err != nil {
		return nil, err
	}
	// 3. 更新任务实例的所有字段
	task.Name = name 
	task.Description = description 
	task.Status = status
	task.Priority = priority
	// 4. 调用任务数据访问对象的Update方法，更新任务
	err = s.TaskDAO.Update(task)
	if err != nil {
		return nil, err
	}
	// 5. 如果更新成功，返回任务实例，nil是错误值
	return task, nil
}

// DeleteTask 删除任务
func (s *TaskService) DeleteTask(id int) error {
	return s.TaskDAO.Delete(id)
}
