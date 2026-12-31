package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/ports"
	"github.com/vkhangstack/hexagonal-architecture/internal/utils"
)

type TaskService struct {
	repo ports.TaskRepository
}

func NewTaskService(repo ports.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(ctx context.Context, authorID string, req domain.CreateTaskRequest) (*domain.Task, error) {
	taskID := "TASK-" + fmt.Sprintf("%04d", time.Now().UnixNano()%10000) // Generate a unique task ID based on timestamp

	status := domain.TaskStatusTodo
	if req.Status != "" {
		status = req.Status
	}

	priority := domain.TaskPriorityMedium
	if req.Priority != "" {
		priority = req.Priority
	}

	task := domain.Task{
		TaskID:       taskID,
		CreatedBy:    utils.StringPtr(authorID),
		Title:        req.Title,
		Status:       status,
		Label:        req.Label,
		Priority:     priority,
		HTML:         req.HTML,
		Lexical:      req.Lexical,
		Description:  req.Description,
		DueAt:        req.DueAt,
		AssigneeID:   req.AssigneeID,
		EnableNotice: req.EnableNotice,
		ReminderAt:   req.ReminderAt,
		TypeReminder: req.TypeReminder,
	}

	created, err := s.repo.CreateTask(ctx, task)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *TaskService) GetTask(ctx context.Context, userID, id string) (*domain.Task, error) {
	if id == "" {
		return nil, errors.New("task id is required")
	}

	task, err := s.repo.GetTaskVisibleTo(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, ownerID, id string, req domain.UpdateTaskRequest) (*domain.Task, error) {
	if id == "" {
		return nil, errors.New("task id is required")
	}

	existing, err := s.repo.GetTaskByOwner(ctx, ownerID, id)
	if err != nil {
		return nil, fmt.Errorf("task not found: %v", err)
	}

	utils.SetIfNotNil(&existing.Title, req.Title)
	utils.SetIfNotNil(&existing.Status, req.Status)
	utils.SetIfNotNil(&existing.Label, req.Label)
	utils.SetIfNotNil(&existing.Priority, req.Priority)
	if req.HTML != nil {
		existing.HTML = req.HTML
	}
	if req.Lexical != nil {
		existing.Lexical = req.Lexical
	}
	if req.Description != nil {
		existing.Description = req.Description
	}
	if req.DueAt != nil {
		existing.DueAt = req.DueAt
	}
	if req.AssigneeID != nil {
		existing.AssigneeID = req.AssigneeID
	}
	if req.EnableNotice != nil {
		existing.EnableNotice = req.EnableNotice
	}
	if req.ReminderAt != nil {
		existing.ReminderAt = req.ReminderAt
	}
	if req.TypeReminder != nil {
		existing.TypeReminder = req.TypeReminder
	}

	updated, err := s.repo.UpdateTask(ctx, id, *existing)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, ownerID, id string) error {
	if id == "" {
		return errors.New("task id is required")
	}

	if _, err := s.repo.GetTaskByOwner(ctx, ownerID, id); err != nil {
		return err
	}

	err := s.repo.DeleteTask(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *TaskService) ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 10
	}

	tasks, total, err := s.repo.ListTasks(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

func (s *TaskService) ListTasksCursor(ctx context.Context, filter domain.TaskFilter, cursor string, limit int) ([]*domain.Task, *string, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	return s.repo.ListTasksCursor(ctx, filter, cursor, limit)
}

func (s *TaskService) ListAllTasks(ctx context.Context) ([]*domain.Task, error) {
	tasks, err := s.repo.ListAllTasks(ctx)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *TaskService) GetTaskStatistics(ctx context.Context, ownerID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	todoCount, _ := s.repo.CountTasksByStatus(ctx, ownerID, domain.TaskStatusTodo)
	inProgressCount, _ := s.repo.CountTasksByStatus(ctx, ownerID, domain.TaskStatusInProgress)
	doneCount, _ := s.repo.CountTasksByStatus(ctx, ownerID, domain.TaskStatusDone)
	cancelledCount, _ := s.repo.CountTasksByStatus(ctx, ownerID, domain.TaskStatusCancelled)

	stats["by_status"] = map[string]int{
		"todo":        todoCount,
		"in_progress": inProgressCount,
		"done":        doneCount,
		"cancelled":   cancelledCount,
	}

	highCount, _ := s.repo.CountTasksByPriority(ctx, ownerID, domain.TaskPriorityHigh)
	criticalCount, _ := s.repo.CountTasksByPriority(ctx, ownerID, domain.TaskPriorityCritical)

	stats["by_priority"] = map[string]int{
		"high":     highCount,
		"critical": criticalCount,
	}

	return stats, nil
}
