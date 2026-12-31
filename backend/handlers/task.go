package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"task-management-backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaskHandler struct {
	DB *gorm.DB
}

type AssigneeResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type TaskResponse struct {
	ID          uint             `json:"id"`
	AssigneeID  uint             `json:"assignee_id"`
	Assignee    AssigneeResponse `json:"assignee"`
	Title       string           `json:"title"`
	Description *string          `json:"description"`
	Status      string           `json:"status"`
	Deadline    string           `json:"deadline"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type taskRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	Deadline    string  `json:"deadline"`
	AssigneeID  uint    `json:"assignee_id"`
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

func toTaskResponse(task models.Task) TaskResponse {
	return TaskResponse{
		ID:         task.ID,
		AssigneeID: task.AssigneeID,
		Assignee: AssigneeResponse{
			ID:   task.Assignee.ID,
			Name: task.Assignee.Name,
		},
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Deadline:    task.Deadline.Format("2006-01-02"),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func parseTaskID(rawID string) (uint, bool) {
	id, err := strconv.ParseUint(rawID, 10, 32)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func normalizeDescription(desc *string) *string {
	if desc == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*desc)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (h *TaskHandler) validateTaskInput(req taskRequest, allowDefaultStatus bool) (string, *string, string, time.Time, models.User, int, string) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return "", nil, "", time.Time{}, models.User{}, http.StatusBadRequest, "Judul task wajib diisi"
	}
	if utf8.RuneCountInString(title) > 150 {
		return "", nil, "", time.Time{}, models.User{}, http.StatusBadRequest, "Judul task maksimal 150 karakter"
	}

	status := strings.TrimSpace(req.Status)
	if status == "" && allowDefaultStatus {
		status = models.StatusTodo
	}
	if !models.IsValidStatus(status) {
		return "", nil, "", time.Time{}, models.User{}, http.StatusBadRequest, "Status harus salah satu dari: todo, in_progress, done"
	}

	deadline, err := time.Parse("2006-01-02", strings.TrimSpace(req.Deadline))
	if err != nil {
		return "", nil, "", time.Time{}, models.User{}, http.StatusBadRequest, "Format deadline harus YYYY-MM-DD"
	}

	if req.AssigneeID == 0 {
		return "", nil, "", time.Time{}, models.User{}, http.StatusBadRequest, "Assignee wajib dipilih"
	}

	var assignee models.User
	if err := h.DB.First(&assignee, req.AssigneeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, "", time.Time{}, models.User{}, http.StatusBadRequest, "Assignee tidak ditemukan"
		}
		return "", nil, "", time.Time{}, models.User{}, http.StatusInternalServerError, "Gagal memeriksa data assignee"
	}

	return title, normalizeDescription(req.Description), status, deadline, assignee, 0, ""
}

func (h *TaskHandler) List(c *gin.Context) {
	var tasks []models.Task
	if err := h.DB.Joins("Assignee").Order("tasks.deadline ASC, tasks.id ASC").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil daftar task",
		})
		return
	}

	response := make([]TaskResponse, 0, len(tasks))
	for _, task := range tasks {
		response = append(response, toTaskResponse(task))
	}

	c.JSON(http.StatusOK, response)
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	id, ok := parseTaskID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID task tidak valid",
		})
		return
	}

	var task models.Task
	if err := h.DB.Joins("Assignee").First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Task tidak ditemukan",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil detail task",
		})
		return
	}

	c.JSON(http.StatusOK, toTaskResponse(task))
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format permintaan tidak valid",
		})
		return
	}

	title, description, status, deadline, assignee, statusCode, errMsg := h.validateTaskInput(req, true)
	if errMsg != "" {
		c.JSON(statusCode, gin.H{
			"message": errMsg,
		})
		return
	}

	task := models.Task{
		Title:       title,
		Description: description,
		Status:      status,
		Deadline:    deadline,
		AssigneeID:  assignee.ID,
	}

	if err := h.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal membuat task",
		})
		return
	}

	task.Assignee = assignee
	c.JSON(http.StatusCreated, toTaskResponse(task))
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, ok := parseTaskID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID task tidak valid",
		})
		return
	}

	var existing models.Task
	if err := h.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Task tidak ditemukan",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data task",
		})
		return
	}

	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format permintaan tidak valid",
		})
		return
	}

	title, description, status, deadline, assignee, statusCode, errMsg := h.validateTaskInput(req, false)
	if errMsg != "" {
		c.JSON(statusCode, gin.H{
			"message": errMsg,
		})
		return
	}

	updates := map[string]any{
		"title":       title,
		"description": description,
		"status":      status,
		"deadline":    deadline,
		"assignee_id": assignee.ID,
		"updated_at":  time.Now(),
	}

	if err := h.DB.Model(&existing).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal memperbarui task",
		})
		return
	}

	var updated models.Task
	if err := h.DB.Joins("Assignee").First(&updated, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil task yang diperbarui",
		})
		return
	}

	c.JSON(http.StatusOK, toTaskResponse(updated))
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, ok := parseTaskID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID task tidak valid",
		})
		return
	}

	var existing models.Task
	if err := h.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Task tidak ditemukan",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data task",
		})
		return
	}

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format permintaan tidak valid",
		})
		return
	}

	status := strings.TrimSpace(req.Status)
	if !models.IsValidStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Status harus salah satu dari: todo, in_progress, done",
		})
		return
	}

	updates := map[string]any{
		"status":     status,
		"updated_at": time.Now(),
	}

	if err := h.DB.Model(&existing).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal memperbarui status task",
		})
		return
	}

	var updated models.Task
	if err := h.DB.Joins("Assignee").First(&updated, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil task yang diperbarui",
		})
		return
	}

	c.JSON(http.StatusOK, toTaskResponse(updated))
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, ok := parseTaskID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "ID task tidak valid",
		})
		return
	}

	result := h.DB.Delete(&models.Task{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal menghapus task",
		})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Task tidak ditemukan",
		})
		return
	}

	c.Status(http.StatusNoContent)
}
