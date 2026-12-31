package chatbot

import (
	"fmt"
	"strings"
	"time"

	"task-management-backend/models"

	"google.golang.org/genai"
	"gorm.io/gorm"
)

type TaskSummary struct {
	ID           uint   `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Status       string `json:"status"`
	Deadline     string `json:"deadline"`
	AssigneeName string `json:"assignee_name"`
}

func buildTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "get_tasks",
					Description: "Mengambil daftar task dari database dengan filter opsional berdasarkan status, tanggal deadline, dan potongan judul.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"statuses": {
								Type:        genai.TypeArray,
								Description: "Daftar status yang dicari. Nilai yang valid: todo, in_progress, done. Untuk task belum selesai gunakan ['todo', 'in_progress'].",
								Items: &genai.Schema{
									Type: genai.TypeString,
									Enum: []string{"todo", "in_progress", "done"},
								},
							},
							"deadline": {
								Type:        genai.TypeString,
								Description: "Filter tanggal deadline dengan format YYYY-MM-DD.",
							},
							"title_contains": {
								Type:        genai.TypeString,
								Description: "Potongan judul task untuk pencarian (tidak peka huruf besar/kecil).",
							},
						},
					},
				},
				{
					Name:        "count_tasks",
					Description: "Menghitung jumlah task dari database dengan filter opsional berdasarkan daftar status.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"statuses": {
								Type:        genai.TypeArray,
								Description: "Daftar status yang dihitung. Nilai yang valid: todo, in_progress, done.",
								Items: &genai.Schema{
									Type: genai.TypeString,
									Enum: []string{"todo", "in_progress", "done"},
								},
							},
						},
					},
				},
			},
		},
	}
}

func getTasks(db *gorm.DB, statuses []string, deadline string, titleContains string) ([]TaskSummary, error) {
	query := db.Model(&models.Task{}).Joins("Assignee")

	validStatuses := filterValidStatuses(statuses)
	if len(validStatuses) > 0 {
		query = query.Where("tasks.status IN ?", validStatuses)
	}

	deadline = strings.TrimSpace(deadline)
	if deadline != "" {
		parsedDeadline, err := time.Parse("2006-01-02", deadline)
		if err != nil {
			return nil, fmt.Errorf("format tanggal deadline tidak valid: %s", deadline)
		}
		query = query.Where("tasks.deadline = ?", parsedDeadline)
	}

	titleContains = strings.TrimSpace(titleContains)
	if titleContains != "" {
		query = query.Where("tasks.title ILIKE ?", "%"+titleContains+"%")
	}

	var tasks []models.Task
	if err := query.Order("tasks.deadline ASC, tasks.id ASC").Find(&tasks).Error; err != nil {
		return nil, err
	}

	results := make([]TaskSummary, 0, len(tasks))
	for _, task := range tasks {
		desc := ""
		if task.Description != nil {
			desc = *task.Description
		}
		results = append(results, TaskSummary{
			ID:           task.ID,
			Title:        task.Title,
			Description:  desc,
			Status:       task.Status,
			Deadline:     task.Deadline.Format("2006-01-02"),
			AssigneeName: task.Assignee.Name,
		})
	}

	return results, nil
}

func countTasks(db *gorm.DB, statuses []string) (int64, error) {
	query := db.Model(&models.Task{})

	validStatuses := filterValidStatuses(statuses)
	if len(validStatuses) > 0 {
		query = query.Where("status IN ?", validStatuses)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func filterValidStatuses(statuses []string) []string {
	result := make([]string, 0, len(statuses))
	for _, status := range statuses {
		s := strings.TrimSpace(status)
		if models.IsValidStatus(s) {
			result = append(result, s)
		}
	}
	return result
}

func parseStringSlice(raw any) []string {
	items, ok := raw.([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		if str, ok := item.(string); ok {
			result = append(result, str)
		}
	}
	return result
}

func parseString(raw any) string {
	if str, ok := raw.(string); ok {
		return str
	}
	return ""
}
