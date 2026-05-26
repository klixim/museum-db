package handlers

import (
	"encoding/json"
	"log/slog"
	"museum-app/internal/models"
	"museum-app/internal/repository"
	"net/http"
	"time"

	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jung-kurt/gofpdf"
)

// Функция транслитерации для корректной генерации PDF без загрузки внешних шрифтов
func transliterate(text string) string {
	cyrillicToLatin := map[rune]string{
		'А': "A", 'Б': "B", 'В': "V", 'Г': "G", 'Д': "D", 'Е': "E", 'Ё': "Yo", 'Ж': "Zh", 'З': "Z", 'И': "I", 'Й': "Y", 'К': "K", 'Л': "L", 'М': "M", 'Н': "N", 'О': "O", 'П': "P", 'Р': "R", 'С': "S", 'Т': "T", 'У': "U", 'Ф': "F", 'Х': "Kh", 'Ц': "Ts", 'Ч': "Ch", 'Ш': "Sh", 'Щ': "Shch", 'Ъ': "", 'Ы': "Y", 'Ь': "", 'Э': "E", 'Ю': "Yu", 'Я': "Ya",
		'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo", 'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch", 'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	}
	var result strings.Builder
	for _, char := range text {
		if replacement, exists := cyrillicToLatin[char]; exists {
			result.WriteString(replacement)
		} else {
			result.WriteRune(char)
		}
	}
	return result.String()
}

type APIHandler struct {
	Repo      *repository.MuseumRepo
	Validator *validator.Validate
}

// LoggingMiddleware обеспечивает структурированное логирование всех HTTP-запросов
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		slog.Info("Получен запрос", "method", r.Method, "path", r.URL.Path, "remote_addr", r.RemoteAddr)
		next.ServeHTTP(w, r)
		slog.Info("Запрос обработан", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
	})
}

var jwtSecret = []byte("museum-super-secret-key-2026")

// AuthMiddleware проверяет наличие и валидность JWT токена
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, `{"error": "Unauthorized"}`, http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, `{"error": "Invalid token"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *APIHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	emp, err := h.Repo.GetEmployeeByLogin(r.Context(), req.Login)
	// В реальном проекте используйте bcrypt для сверки хэшей. Здесь обычное сравнение под seed "hash"
	if err != nil || emp.PasswordHash != req.Password {
		http.Error(w, `{"error": "Invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	// Упрощенная трансляция должности в роль
	role := "researcher"
	if emp.Position == "Главный хранитель" || emp.Login == "ivanov_curator" {
		role = "curator"
	} else if emp.Login == "admin" {
		role = "admin_db"
	} else if emp.Position == "Экскурсовод" {
		role = "guide"
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  emp.ID,
		"role": role,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenStr, _ := token.SignedString(jwtSecret)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.LoginResponse{Token: tokenStr, Role: role, EmployeeID: emp.ID, FullName: emp.FullName})
}

func (h *APIHandler) GetExhibits(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	filter := models.ExhibitFilter{
		InventoryNumber: r.URL.Query().Get("inv_num"),
		AuthorName:      r.URL.Query().Get("author"),
		Title:           r.URL.Query().Get("title"),
		Material:        r.URL.Query().Get("material"),
		LocationType:    r.URL.Query().Get("loc_type"),
	}

	exhibits, err := h.Repo.GetAllExhibits(r.Context(), filter)
	if err != nil {
		slog.Error("Ошибка получения списка экспонатов", "error", err)
		http.Error(w, `{"error": "Failed to fetch exhibits"}`, http.StatusInternalServerError)
		return
	}

	if exhibits == nil {
		exhibits = []models.Exhibit{}
	}

	json.NewEncoder(w).Encode(exhibits)
}

func (h *APIHandler) MoveExhibit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req models.MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("Некорректный JSON при перемещении", "error", err)
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	// Валидация DTO перед отправкой в БД
	if err := h.Validator.Struct(req); err != nil {
		slog.Warn("Ошибка валидации DTO", "error", err)
		http.Error(w, `{"error": "Validation failed", "details": "`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	if err := h.Repo.MoveExhibit(r.Context(), req); err != nil {
		slog.Error("Транзакционная ошибка при перемещении", "exhibit_id", req.ExhibitID, "error", err)
		http.Error(w, `{"error": "Failed to move exhibit"}`, http.StatusInternalServerError)
		return
	}
	slog.Info("Экспонат успешно перемещен", "exhibit_id", req.ExhibitID, "to_location_id", req.ToLocationID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "success"}`))
}

func (h *APIHandler) DecommissionExhibit(w http.ResponseWriter, r *http.Request) {
	exhibitID := r.URL.Query().Get("id")
	var req models.DecommissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	if err := h.Repo.DecommissionExhibit(r.Context(), exhibitID, req.EmployeeID); err != nil {
		slog.Error("Ошибка при списании", "error", err)
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status": "success"}`))
}

func (h *APIHandler) SendToRestoration(w http.ResponseWriter, r *http.Request) {
	exhibitID := r.URL.Query().Get("id")
	var req models.DecommissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	if err := h.Repo.SendToRestoration(r.Context(), exhibitID, req.EmployeeID); err != nil {
		slog.Error("Ошибка при отправке на реставрацию", "error", err)
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status": "success"}`))
}

func (h *APIHandler) RestoreExhibit(w http.ResponseWriter, r *http.Request) {
	exhibitID := r.URL.Query().Get("id")
	var req models.DecommissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid payload"}`, http.StatusBadRequest)
		return
	}

	if err := h.Repo.RestoreExhibit(r.Context(), exhibitID, req.EmployeeID); err != nil {
		slog.Error("Ошибка при восстановлении", "error", err)
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status": "success"}`))
}

func (h *APIHandler) GetMovements(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")
	movements, err := h.Repo.GetExhibitMovements(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error": "Failed"}`, http.StatusInternalServerError)
		return
	}
	if movements == nil {
		movements = []models.Movement{}
	}
	json.NewEncoder(w).Encode(movements)
}

func (h *APIHandler) GetRestorationLog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")
	logs, err := h.Repo.GetRestorationLog(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error": "Failed"}`, http.StatusInternalServerError)
		return
	}
	if logs == nil {
		logs = []models.RestorationLog{}
	}
	json.NewEncoder(w).Encode(logs)
}

func (h *APIHandler) ExportPDF(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error": "Missing exhibit ID"}`, http.StatusBadRequest)
		return
	}

	ex, err := h.Repo.GetExhibitByID(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error": "Exhibit not found"}`, http.StatusNotFound)
		return
	}

	movements, err := h.Repo.GetExhibitMovements(r.Context(), id)
	if err != nil {
		movements = []models.Movement{}
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "MUSEUM EXHIBIT PASSPORT")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(45, 8, "Inventory Number: ", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 8, ex.InventoryNumber, "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(45, 8, "Title: ", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 8, transliterate(ex.Title), "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(45, 8, "Author: ", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	author := transliterate(ex.AuthorName)
	if author == "" {
		author = "Unknown"
	}
	pdf.CellFormat(0, 8, author, "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(45, 8, "Dimensions: ", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	dim := transliterate(ex.Dimensions)
	if dim == "" {
		dim = "N/A"
	}
	pdf.CellFormat(0, 8, dim, "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(45, 8, "Material: ", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 8, transliterate(ex.Material), "", 1, "", false, 0, "")

	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(45, 8, "Current Location: ", "", 0, "", false, 0, "")
	pdf.SetFont("Arial", "", 12)
	loc := transliterate(ex.LocationName)
	if loc == "" {
		loc = "Decommissioned (Archive)"
	}
	pdf.CellFormat(0, 8, loc, "", 1, "", false, 0, "")

	pdf.Ln(10)
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 10, "Movement History:")
	pdf.Ln(10)

	if len(movements) == 0 {
		pdf.SetFont("Arial", "I", 12)
		pdf.Cell(0, 8, "No movements recorded.")
		pdf.Ln(10)
	} else {
		pdf.SetFont("Arial", "B", 10)
		pdf.CellFormat(35, 8, "Date", "1", 0, "C", false, 0, "")
		pdf.CellFormat(60, 8, "From", "1", 0, "C", false, 0, "")
		pdf.CellFormat(60, 8, "To", "1", 1, "C", false, 0, "")

		pdf.SetFont("Arial", "", 10)
		for _, m := range movements {
			pdf.CellFormat(35, 8, m.Date, "1", 0, "C", false, 0, "")
			fromLoc := transliterate(m.FromLocation)
			if len(fromLoc) > 30 {
				fromLoc = fromLoc[:27] + "..."
			}
			pdf.CellFormat(60, 8, fromLoc, "1", 0, "C", false, 0, "")
			toLoc := transliterate(m.ToLocation)
			if len(toLoc) > 30 {
				toLoc = toLoc[:27] + "..."
			}
			pdf.CellFormat(60, 8, toLoc, "1", 1, "C", false, 0, "")
		}
		pdf.Ln(10)
	}

	pdf.SetFont("Arial", "I", 10)
	pdf.Cell(40, 10, "Document generated automatically by Museum DB System.")

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="passport_`+ex.InventoryNumber+`.pdf"`)

	if err := pdf.Output(w); err != nil {
		slog.Error("PDF gen error", "error", err)
	}
}

func (h *APIHandler) GetAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	data, err := h.Repo.GetAllAuthors(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Failed"}`, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = []models.Author{}
	}
	json.NewEncoder(w).Encode(data)
}

func (h *APIHandler) GetExhibitions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	data, err := h.Repo.GetAllExhibitions(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Failed"}`, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = []models.Exhibition{}
	}
	json.NewEncoder(w).Encode(data)
}

func (h *APIHandler) GetAllMovements(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	data, err := h.Repo.GetAllMovements(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Failed"}`, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = []models.GlobalMovement{}
	}
	json.NewEncoder(w).Encode(data)
}

func (h *APIHandler) GetReports(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	data, err := h.Repo.GetReports(r.Context())
	if err != nil {
		http.Error(w, `{"error": "Failed"}`, http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = []models.Report{}
	}
	json.NewEncoder(w).Encode(data)
}
