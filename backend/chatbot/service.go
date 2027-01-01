package chatbot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"google.golang.org/genai"
	"gorm.io/gorm"
)

var ErrNotConfigured = errors.New("GEMINI_API_KEY belum diatur")

type Service struct {
	DB     *gorm.DB
	APIKey string
	Model  string
}

func NewService(db *gorm.DB, apiKey, model string) *Service {
	if strings.TrimSpace(model) == "" {
		model = "gemini-3.8-flash"
	}
	return &Service{
		DB:     db,
		APIKey: strings.TrimSpace(apiKey),
		Model:  strings.TrimSpace(model),
	}
}

func (s *Service) Ask(ctx context.Context, message string) (string, error) {
	if s.APIKey == "" {
		return "", ErrNotConfigured
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  s.APIKey,
		Backend: genai.BackendGeminiAPI,
		// Coba ulang otomatis, maksimal 4 kali, jika server Gemini sedang sibuk.
		HTTPOptions: genai.HTTPOptions{
			RetryOptions: &genai.HTTPRetryOptions{Attempts: genai.Ptr[int32](4)},
		},
	})
	if err != nil {
		return "", err
	}

	today, err := todayJakarta()
	if err != nil {
		return "", err
	}

	systemPrompt := fmt.Sprintf(
		"Kamu adalah asisten aplikasi Task Management. "+
			"Tanggal hari ini (zona waktu Asia/Jakarta) adalah %s. "+
			"Aturan status: 'belum selesai' berarti status 'todo' dan 'in_progress'; 'sudah selesai' berarti status 'done'. "+
			"Untuk pertanyaan tentang task, selalu panggil fungsi get_tasks atau count_tasks sebelum menjawab. "+
			"Sapaan boleh langsung dijawab tanpa memanggil fungsi. "+
			"Jangan pernah menulis SQL atau mengarang data. "+
			"Jawab hanya berdasarkan hasil fungsi dalam bahasa Indonesia yang singkat dan jelas. "+
			"Tulis jawaban sebagai teks biasa tanpa format Markdown seperti tanda bintang. "+
			"Jika data yang dicari tidak ada, katakan dengan jelas bahwa datanya tidak ada.",
		today,
	)

	config := &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(systemPrompt, genai.RoleUser),
		Tools:             buildTools(),
	}

	contents := []*genai.Content{
		genai.NewContentFromText(message, genai.RoleUser),
	}

	for step := 0; step < 5; step++ {
		resp, err := client.Models.GenerateContent(ctx, s.Model, contents, config)
		if err != nil {
			return "", err
		}

		functionCalls := resp.FunctionCalls()
		if len(functionCalls) == 0 {
			reply := strings.TrimSpace(resp.Text())
			if reply == "" {
				return "Maaf, saya tidak dapat menghasilkan jawaban saat ini.", nil
			}
			return reply, nil
		}

		if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
			contents = append(contents, resp.Candidates[0].Content)
		}

		responseParts := make([]*genai.Part, 0, len(functionCalls))
		for _, call := range functionCalls {
			result := s.executeTool(call)
			part := genai.NewPartFromFunctionResponse(call.Name, result)
			if part.FunctionResponse != nil && call.ID != "" {
				part.FunctionResponse.ID = call.ID
			}
			responseParts = append(responseParts, part)
		}

		contents = append(contents, genai.NewContentFromParts(responseParts, genai.RoleUser))
	}

	return "Maaf, pertanyaan membutuhkan terlalu banyak langkah untuk diproses.", nil
}

func (s *Service) executeTool(call *genai.FunctionCall) map[string]any {
	switch call.Name {
	case "get_tasks":
		statuses := parseStringSlice(call.Args["statuses"])
		deadline := parseString(call.Args["deadline"])
		titleContains := parseString(call.Args["title_contains"])

		tasks, err := getTasks(s.DB, statuses, deadline, titleContains)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{
			"tasks": tasks,
			"total": len(tasks),
		}

	case "count_tasks":
		statuses := parseStringSlice(call.Args["statuses"])

		count, err := countTasks(s.DB, statuses)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		return map[string]any{
			"count": count,
		}

	default:
		return map[string]any{"error": "fungsi tidak dikenal"}
	}
}

func todayJakarta() (string, error) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return "", err
	}
	return time.Now().In(loc).Format("2006-01-02"), nil
}
