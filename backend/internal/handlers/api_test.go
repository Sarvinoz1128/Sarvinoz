package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"maktab-platform/internal/auth"
	"maktab-platform/internal/db"
	"maktab-platform/internal/handlers"
	"maktab-platform/internal/models"
)

func setupTestServer(t *testing.T) http.Handler {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("db open failed: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	authSvc := auth.NewService("test-secret")
	authH := handlers.NewAuthHandler(conn, authSvc)
	schoolH := handlers.NewSchoolHandler(conn)
	adminH := handlers.NewAdminHandler(conn, schoolH)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/register", authH.Register)
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("GET /api/me", authSvc.RequireAuth(authH.Me))
	mux.HandleFunc("PUT /api/me/region", authSvc.RequireAuth(authH.UpdateRegion))
	mux.HandleFunc("GET /api/schools", schoolH.ListSchools)
	mux.HandleFunc("GET /api/schools/compare", schoolH.CompareSchools)
	mux.HandleFunc("GET /api/schools/{id}", schoolH.GetSchool)
	mux.HandleFunc("POST /api/admin/schools", authSvc.RequireAdmin(adminH.CreateSchool))
	return mux
}

func TestSeededSchoolsAndAuthFlow(t *testing.T) {
	srv := setupTestServer(t)

	// 1. List seeded schools
	req := httptest.NewRequest(http.MethodGet, "/api/schools?is_central=true", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var schools []models.School
	if err := json.Unmarshal(rec.Body.Bytes(), &schools); err != nil {
		t.Fatalf("unmarshal schools: %v", err)
	}
	if len(schools) == 0 {
		t.Fatal("expected seeded central schools")
	}

	// 2. Register user and verify non-admin cannot create school
	regBody, _ := json.Marshal(models.RegisterRequest{
		FullName: "Test Otaona",
		Email:    "testuser@maktab.uz",
		Password: "password123",
		Region:   "Toshkent - Chilonzor",
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(regBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("register expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var authResp models.AuthResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &authResp)

	schoolBody, _ := json.Marshal(models.SchoolUpsertRequest{
		Name:       "Unauthorized School",
		Region:     "Toshkent - Chilonzor",
		Address:    "Test ko'chasi 1",
		TuitionMin: 1000000,
		TuitionMax: 2000000,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/admin/schools", bytes.NewReader(schoolBody))
	req.Header.Set("Authorization", "Bearer "+authResp.Token)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin, got %d", rec.Code)
	}

	// 3. Login as seeded admin and create school
	loginBody, _ := json.Marshal(models.LoginRequest{
		Email:    "admin@maktab.uz",
		Password: "admin123",
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("admin login expected 200, got %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &authResp)

	req = httptest.NewRequest(http.MethodPost, "/api/admin/schools", bytes.NewReader(schoolBody))
	req.Header.Set("Authorization", "Bearer "+authResp.Token)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin create school expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}
