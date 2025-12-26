package repository

import (
	"database/sql"
	"time"

	"github.com/VladErmolovich/task-manager-api/database"
	"github.com/VladErmolovich/task-manager-api/models"
)

func GetAllTasks() ([]models.Task, error) {
	rows, err := database.DB.Query(`
		SELECT id, title, description, status, created_at, updated_at 
		FROM tasks 
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		var createdAt, updatedAt string

		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, err
		}

		task.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		task.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)

		tasks = append(tasks, task)
	}

	return tasks, nil
}

func GetTaskByID(id int) (*models.Task, error) {
	var task models.Task
	var createdAt, updatedAt string

	err := database.DB.QueryRow(`
		SELECT id, title, description, status, created_at, updated_at 
		FROM tasks 
		WHERE id = ?
	`, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&createdAt,
		&updatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	task.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	task.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)

	return &task, nil
}

func CreateTask(taskReq models.TaskRequest) (*models.Task, error) {
	if taskReq.Status == "" {
		taskReq.Status = "pending"
	}
	if taskReq.Status != "pending" && taskReq.Status != "in_progress" && taskReq.Status != "completed" {
		taskReq.Status = "pending"
	}

	result, err := database.DB.Exec(`
		INSERT INTO tasks (title, description, status) 
		VALUES (?, ?, ?)
	`, taskReq.Title, taskReq.Description, taskReq.Status)

	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return GetTaskByID(int(id))
}

func UpdateTask(id int, taskReq models.TaskRequest) (*models.Task, error) {
	if taskReq.Status != "" &&
		taskReq.Status != "pending" &&
		taskReq.Status != "in_progress" &&
		taskReq.Status != "completed" {
		taskReq.Status = "pending"
	}

	_, err := database.DB.Exec(`
		UPDATE tasks 
		SET title = ?, description = ?, status = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`, taskReq.Title, taskReq.Description, taskReq.Status, id)

	if err != nil {
		return nil, err
	}

	return GetTaskByID(id)
}

func DeleteTask(id int) error {
	_, err := database.DB.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}
