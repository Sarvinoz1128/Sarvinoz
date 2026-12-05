package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"maktab-platform/internal/models"
)

// AdminHandler serves admin-only school, facility, image, and news management endpoints.
type AdminHandler struct {
	db      *sql.DB
	schools *SchoolHandler
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(db *sql.DB, schools *SchoolHandler) *AdminHandler {
	return &AdminHandler{db: db, schools: schools}
}

// CreateSchool creates a new private school along with its assigned facilities.
func (h *AdminHandler) CreateSchool(w http.ResponseWriter, r *http.Request) {
	var req models.SchoolUpsertRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errMsg := validateSchoolRequest(&req); errMsg != "" {
		writeError(w, http.StatusBadRequest, errMsg)
		return
	}

	tx, err := h.db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Tranzaksiyani boshlashda xatolik")
		return
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO schools (name, region, address, is_central, latitude, longitude, tuition_min, tuition_max, education_quality, advantages, description)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Name, req.Region, req.Address, boolToInt(req.IsCentral),
		req.Latitude, req.Longitude, req.TuitionMin, req.TuitionMax,
		req.EducationQuality, req.Advantages, req.Description,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktabni yaratishda xatolik")
		return
	}
	schoolID, _ := res.LastInsertId()

	if err := replaceSchoolFacilities(tx, schoolID, req.Facilities); err != nil {
		writeError(w, http.StatusBadRequest, "Qulayliklarni biriktirishda xatolik")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Ma'lumotlarni saqlashda xatolik")
		return
	}

	school, err := h.schools.fetchSchoolByID(schoolID, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Yaratilgan maktabni o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusCreated, school)
}

// UpdateSchool updates an existing private school's details, prices, conditions, and facilities.
func (h *AdminHandler) UpdateSchool(w http.ResponseWriter, r *http.Request) {
	schoolID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req models.SchoolUpsertRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if errMsg := validateSchoolRequest(&req); errMsg != "" {
		writeError(w, http.StatusBadRequest, errMsg)
		return
	}

	tx, err := h.db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Tranzaksiyani boshlashda xatolik")
		return
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`UPDATE schools
		 SET name = ?, region = ?, address = ?, is_central = ?, latitude = ?, longitude = ?,
		     tuition_min = ?, tuition_max = ?, education_quality = ?, advantages = ?, description = ?,
		     updated_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		req.Name, req.Region, req.Address, boolToInt(req.IsCentral),
		req.Latitude, req.Longitude, req.TuitionMin, req.TuitionMax,
		req.EducationQuality, req.Advantages, req.Description, schoolID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktabni yangilashda xatolik")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "Maktab topilmadi")
		return
	}

	if err := replaceSchoolFacilities(tx, schoolID, req.Facilities); err != nil {
		writeError(w, http.StatusBadRequest, "Qulayliklarni yangilashda xatolik")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "O'zgarishlarni saqlashda xatolik")
		return
	}

	school, err := h.schools.fetchSchoolByID(schoolID, true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktabni o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, school)
}

// DeleteSchool removes a school by ID.
func (h *AdminHandler) DeleteSchool(w http.ResponseWriter, r *http.Request) {
	schoolID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.db.Exec(`DELETE FROM schools WHERE id = ?`, schoolID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktabni o'chirishda xatolik")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "Maktab topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// AddSchoolImage attaches an image URL and caption to a school.
func (h *AdminHandler) AddSchoolImage(w http.ResponseWriter, r *http.Request) {
	schoolID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req models.AddImageRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.ImageURL = strings.TrimSpace(req.ImageURL)
	req.Caption = strings.TrimSpace(req.Caption)
	if req.ImageURL == "" {
		writeError(w, http.StatusBadRequest, "Rasm manzili (URL) bo'sh bo'lmasligi kerak")
		return
	}

	res, err := h.db.Exec(
		`INSERT INTO school_images (school_id, image_url, caption, sort_order) VALUES (?, ?, ?, ?)`,
		schoolID, req.ImageURL, req.Caption, req.SortOrder,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Rasmni qo'shishda xatolik (maktab mavjudligini tekshiring)")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, models.SchoolImage{
		ID:        id,
		SchoolID:  schoolID,
		ImageURL:  req.ImageURL,
		Caption:   req.Caption,
		SortOrder: req.SortOrder,
	})
}

// DeleteSchoolImage removes an image by its ID.
func (h *AdminHandler) DeleteSchoolImage(w http.ResponseWriter, r *http.Request) {
	imageID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.db.Exec(`DELETE FROM school_images WHERE id = ?`, imageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Rasmni o'chirishda xatolik")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "Rasm topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// CreateFacility adds a new facility category to the catalog.
func (h *AdminHandler) CreateFacility(w http.ResponseWriter, r *http.Request) {
	var req models.CreateFacilityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Icon = strings.TrimSpace(req.Icon)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Qulaylik nomi kiritilishi shart")
		return
	}
	if req.Icon == "" {
		req.Icon = "check"
	}

	res, err := h.db.Exec(`INSERT INTO facilities (name, icon) VALUES (?, ?)`, req.Name, req.Icon)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "Bunday nomli qulaylik allaqachon mavjud")
			return
		}
		writeError(w, http.StatusInternalServerError, "Qulaylikni yaratishda xatolik")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, models.Facility{ID: id, Name: req.Name, Icon: req.Icon})
}

// CreateNews publishes news or tuition price updates for a specific school or platform-wide.
func (h *AdminHandler) CreateNews(w http.ResponseWriter, r *http.Request) {
	var req models.CreateNewsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Title == "" || req.Content == "" {
		writeError(w, http.StatusBadRequest, "Yangilik sarlavhasi va matni kiritilishi shart")
		return
	}

	var schoolArg any
	if req.SchoolID != nil && *req.SchoolID > 0 {
		schoolArg = *req.SchoolID
	}

	res, err := h.db.Exec(
		`INSERT INTO news (school_id, title, content) VALUES (?, ?, ?)`,
		schoolArg, req.Title, req.Content,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Yangilikni saqlashda xatolik")
		return
	}
	id, _ := res.LastInsertId()

	var item models.NewsItem
	var sid sql.NullInt64
	_ = h.db.QueryRow(
		`SELECT n.id, n.school_id, COALESCE(s.name, ''), n.title, n.content, n.published_at
		 FROM news n LEFT JOIN schools s ON s.id = n.school_id WHERE n.id = ?`,
		id,
	).Scan(&item.ID, &sid, &item.SchoolName, &item.Title, &item.Content, &item.PublishedAt)
	if sid.Valid {
		v := sid.Int64
		item.SchoolID = &v
	}

	writeJSON(w, http.StatusCreated, item)
}

// DeleteNews deletes a news item by ID.
func (h *AdminHandler) DeleteNews(w http.ResponseWriter, r *http.Request) {
	newsID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.db.Exec(`DELETE FROM news WHERE id = ?`, newsID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Yangilikni o'chirishda xatolik")
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		writeError(w, http.StatusNotFound, "Yangilik topilmadi")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func validateSchoolRequest(req *models.SchoolUpsertRequest) string {
	req.Name = strings.TrimSpace(req.Name)
	req.Region = strings.TrimSpace(req.Region)
	req.Address = strings.TrimSpace(req.Address)
	req.EducationQuality = strings.TrimSpace(req.EducationQuality)
	req.Advantages = strings.TrimSpace(req.Advantages)
	req.Description = strings.TrimSpace(req.Description)

	if req.Name == "" || req.Region == "" || req.Address == "" {
		return "Maktab nomi, hududi va manzili kiritilishi shart"
	}
	if req.TuitionMin < 0 || req.TuitionMax < 0 || (req.TuitionMax > 0 && req.TuitionMin > req.TuitionMax) {
		return "Kontrakt narxi oralig'i noto'g'ri kiritilgan"
	}
	return ""
}

func replaceSchoolFacilities(tx *sql.Tx, schoolID int64, facilities []models.SchoolFacilityInput) error {
	if _, err := tx.Exec(`DELETE FROM school_facilities WHERE school_id = ?`, schoolID); err != nil {
		return err
	}
	for _, f := range facilities {
		if f.FacilityID <= 0 {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO school_facilities (school_id, facility_id, details) VALUES (?, ?, ?)`,
			schoolID, f.FacilityID, strings.TrimSpace(f.Details),
		); err != nil {
			return err
		}
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
