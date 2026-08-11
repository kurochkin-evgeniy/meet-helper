// internal/adapters/http/handlers.go
package http

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"meet-helper/internal/application"
	"meet-helper/internal/config"

	"github.com/go-chi/chi/v5"
)

type registerRequest struct {
	ExternalID string `json:"external_id"`
}

type registerResponse struct {
	APIKey string `json:"api_key"`
	UserID int64  `json:"user_id"`
}

func registerHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", "некорректный JSON")
			return
		}
		if req.ExternalID == "" {
			writeError(w, http.StatusBadRequest, "invalid_argument", "external_id обязателен")
			return
		}
		user, err := app.UserService.Register(r.Context(), req.ExternalID)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		key, err := generateAPIKey()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "не удалось сгенерировать ключ")
			return
		}
		if err := app.ApiKeyRepo.Create(r.Context(), user.ID, hashKey(key)); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "не удалось сохранить ключ")
			return
		}
		writeJSON(w, http.StatusCreated, registerResponse{APIKey: key, UserID: user.ID})
	}
}

func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func parseMeetingID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_argument", "некорректный идентификатор встречи")
		return 0, false
	}
	return id, true
}

type meetingListResponse struct {
	ID        int64  `json:"id"`
	FileName  string `json:"file_name"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	Summary   string `json:"summary,omitempty"`
}

func listHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := UserIDFromContext(r.Context())
		user, err := app.UserRepo.GetByID(r.Context(), userID)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		meetings, err := app.MeetingRepo.ListByUser(r.Context(), user.ID)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		out := make([]meetingListResponse, 0, len(meetings))
		for _, m := range meetings {
			resp := meetingListResponse{
				ID: m.ID, FileName: m.FileName, Status: m.Status,
				CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
			}
			if s, err := app.TaskRepo.GetSummary(r.Context(), m.ID); err == nil {
				resp.Summary = s.Text
			}
			out = append(out, resp)
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func uploadHandler(app *application.App, cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := UserIDFromContext(r.Context())
		r.Body = http.MaxBytesReader(w, r.Body, cfg.MaxUploadSize)
		if err := r.ParseMultipartForm(cfg.MaxUploadSize); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", "файл слишком большой или повреждён")
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", "поле file обязательно")
			return
		}
		defer file.Close()

		tmp, err := os.CreateTemp("", "upload-*"+filepath.Ext(header.Filename))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "не удалось создать временный файл")
			return
		}
		defer os.Remove(tmp.Name())
		defer tmp.Close()

		if _, err := io.Copy(tmp, file); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "не удалось сохранить файл")
			return
		}

		meetingID, err := app.MeetingService.Load(r.Context(), userID, tmp.Name())
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"id": meetingID, "status": "created"})
	}
}

func getHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseMeetingID(w, r)
		if !ok {
			return
		}
		userID := UserIDFromContext(r.Context())
		m, tr, err := app.MeetingService.Get(r.Context(), userID, id)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		resp := map[string]any{
			"id": m.ID, "file_name": m.FileName, "status": m.Status,
			"created_at": m.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if tr != nil {
			resp["transcription"] = tr.Text
		}
		if s, err := app.TaskRepo.GetSummary(r.Context(), id); err == nil {
			resp["summary"] = s.Text
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func statusHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseMeetingID(w, r)
		if !ok {
			return
		}
		userID := UserIDFromContext(r.Context())
		m, task, err := app.TaskService.Status(r.Context(), userID, id)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		resp := map[string]any{
			"id": m.ID, "status": task.Status,
			"created_at": m.CreatedAt.Format("2006-01-02 15:04:05"),
			"updated_at": task.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
		if m.ErrorMessage != "" {
			resp["error_message"] = m.ErrorMessage
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

type chatRequest struct {
	Question string `json:"question"`
}

func chatHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseMeetingID(w, r)
		if !ok {
			return
		}
		userID := UserIDFromContext(r.Context())
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", "некорректный JSON")
			return
		}
		qa, err := app.ChatService.Chat(r.Context(), userID, id, req.Question)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"question": qa.Question, "answer": qa.Answer})
	}
}

func retryHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseMeetingID(w, r)
		if !ok {
			return
		}
		userID := UserIDFromContext(r.Context())
		if err := app.TaskService.Retry(r.Context(), userID, id); err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": "created"})
	}
}

func deleteHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseMeetingID(w, r)
		if !ok {
			return
		}
		userID := UserIDFromContext(r.Context())
		if err := app.MeetingService.Delete(r.Context(), userID, id); err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func searchHandler(app *application.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q == "" {
			writeError(w, http.StatusBadRequest, "invalid_argument", "параметр q обязателен")
			return
		}
		userID := UserIDFromContext(r.Context())
		meetings, err := app.MeetingService.Find(r.Context(), userID, q)
		if err != nil {
			status, code := mapError(err)
			writeError(w, status, code, err.Error())
			return
		}
		out := make([]meetingListResponse, 0, len(meetings))
		for _, m := range meetings {
			out = append(out, meetingListResponse{
				ID: m.ID, FileName: m.FileName, Status: m.Status,
				CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
		writeJSON(w, http.StatusOK, out)
	}
}
