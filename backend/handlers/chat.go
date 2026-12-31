package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"task-management-backend/chatbot"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	Service *chatbot.Service
}

type chatRequest struct {
	Message string `json:"message"`
}

func (h *ChatHandler) Ask(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Format permintaan tidak valid",
		})
		return
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Pesan wajib diisi",
		})
		return
	}

	reply, err := h.Service.Ask(c.Request.Context(), message)
	if err != nil {
		if errors.Is(err, chatbot.ErrNotConfigured) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"message": "Layanan chatbot belum dikonfigurasi. Isi GEMINI_API_KEY di file backend/.env terlebih dahulu.",
			})
			return
		}
		log.Printf("Chatbot gagal: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"message": "Layanan chatbot sedang tidak tersedia. Silakan coba lagi nanti.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reply": reply,
	})
}
