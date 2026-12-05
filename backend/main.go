package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"maktab-platform/internal/auth"
	"maktab-platform/internal/db"
	"maktab-platform/internal/handlers"
)

func main() {
	port := envOrDefault("PORT", "8080")
	dbPath := envOrDefault("DB_PATH", "./maktablar.db")
	jwtSecret := envOrDefault("JWT_SECRET", "maktablar-dev-secret-change-in-prod")
	staticDir := envOrDefault("STATIC_DIR", "../frontend/dist")

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("Ma'lumotlar bazasini ishga tushirishda xatolik: %v", err)
	}
	defer conn.Close()

	authSvc := auth.NewService(jwtSecret)
	authHandler := handlers.NewAuthHandler(conn, authSvc)
	schoolHandler := handlers.NewSchoolHandler(conn)
	adminHandler := handlers.NewAdminHandler(conn, schoolHandler)

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// Authentication & Profile
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("GET /api/me", authSvc.RequireAuth(authHandler.Me))
	mux.HandleFunc("PUT /api/me/region", authSvc.RequireAuth(authHandler.UpdateRegion))

	// Public & User discovery
	mux.HandleFunc("GET /api/schools", schoolHandler.ListSchools)
	mux.HandleFunc("GET /api/schools/compare", schoolHandler.CompareSchools)
	mux.HandleFunc("GET /api/schools/{id}", schoolHandler.GetSchool)
	mux.HandleFunc("GET /api/facilities", schoolHandler.ListFacilities)
	mux.HandleFunc("GET /api/news", schoolHandler.ListNews)
	mux.HandleFunc("GET /api/regions", schoolHandler.ListRegions)

	// Admin management
	mux.HandleFunc("POST /api/admin/schools", authSvc.RequireAdmin(adminHandler.CreateSchool))
	mux.HandleFunc("PUT /api/admin/schools/{id}", authSvc.RequireAdmin(adminHandler.UpdateSchool))
	mux.HandleFunc("DELETE /api/admin/schools/{id}", authSvc.RequireAdmin(adminHandler.DeleteSchool))
	mux.HandleFunc("POST /api/admin/schools/{id}/images", authSvc.RequireAdmin(adminHandler.AddSchoolImage))
	mux.HandleFunc("DELETE /api/admin/images/{id}", authSvc.RequireAdmin(adminHandler.DeleteSchoolImage))
	mux.HandleFunc("POST /api/admin/facilities", authSvc.RequireAdmin(adminHandler.CreateFacility))
	mux.HandleFunc("POST /api/admin/news", authSvc.RequireAdmin(adminHandler.CreateNews))
	mux.HandleFunc("DELETE /api/admin/news/{id}", authSvc.RequireAdmin(adminHandler.DeleteNews))

	// Optional static Svelte build serving
	if info, err := os.Stat(staticDir); err == nil && info.IsDir() {
		mux.Handle("/", spaHandler(staticDir))
	}

	addr := ":" + port
	log.Printf("Xususiy Maktablar Platformasi API serveri http://localhost%s da ishlamoqda", addr)
	if err := http.ListenAndServe(addr, handlers.WithCORS(mux)); err != nil {
		log.Fatalf("Server xatosi: %v", err)
	}
}

func spaHandler(staticDir string) http.Handler {
	fileServer := http.FileServer(http.Dir(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		target := filepath.Join(staticDir, cleanPath)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
