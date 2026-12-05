package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"maktab-platform/internal/auth"
	"maktab-platform/internal/models"
)

// AuthHandler serves authentication and user profile endpoints.
type AuthHandler struct {
	db   *sql.DB
	auth *auth.Service
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(db *sql.DB, authSvc *auth.Service) *AuthHandler {
	return &AuthHandler{db: db, auth: authSvc}
}

// Register creates a new user account and returns a JWT token.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Region = strings.TrimSpace(req.Region)

	if req.FullName == "" || req.Email == "" || len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "Ism, email va kamida 6 belgili parol kiritilishi shart")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Parolni xeshlashda xatolik")
		return
	}

	res, err := h.db.Exec(
		`INSERT INTO users (full_name, email, password_hash, role, region) VALUES (?, ?, ?, 'user', ?)`,
		req.FullName, req.Email, hash, req.Region,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "Bu email bilan foydalanuvchi allaqachon ro'yxatdan o'tgan")
			return
		}
		writeError(w, http.StatusInternalServerError, "Foydalanuvchini saqlashda xatolik")
		return
	}

	userID, _ := res.LastInsertId()
	user, err := h.getUserByID(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Foydalanuvchini o'qishda xatolik")
		return
	}

	token, err := h.auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Token yaratishda xatolik")
		return
	}

	writeJSON(w, http.StatusCreated, models.AuthResponse{Token: token, User: *user})
}

// Login authenticates a user by email and password.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email := strings.TrimSpace(strings.ToLower(req.Email))

	var user models.User
	var passwordHash string
	err := h.db.QueryRow(
		`SELECT id, full_name, email, password_hash, role, region, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.FullName, &user.Email, &passwordHash, &user.Role, &user.Region, &user.CreatedAt)
	if err != nil || !auth.VerifyPassword(req.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "Email yoki parol noto'g'ri")
		return
	}

	token, err := h.auth.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Token yaratishda xatolik")
		return
	}

	writeJSON(w, http.StatusOK, models.AuthResponse{Token: token, User: user})
}

// Me returns the authenticated user's profile.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	user, err := h.getUserByID(claims.UserID)
	if err != nil {
		writeError(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// UpdateRegion saves the authenticated user's preferred region.
func (h *AuthHandler) UpdateRegion(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var req models.UpdateRegionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	region := strings.TrimSpace(req.Region)
	if _, err := h.db.Exec(`UPDATE users SET region = ? WHERE id = ?`, region, claims.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "Hududni yangilashda xatolik")
		return
	}
	user, err := h.getUserByID(claims.UserID)
	if err != nil {
		writeError(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) getUserByID(id int64) (*models.User, error) {
	var user models.User
	err := h.db.QueryRow(
		`SELECT id, full_name, email, role, region, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.FullName, &user.Email, &user.Role, &user.Region, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
