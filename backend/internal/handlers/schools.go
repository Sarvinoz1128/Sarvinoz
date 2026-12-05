package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"maktab-platform/internal/models"
)

// SchoolHandler serves public school discovery, comparison, facility, and news endpoints.
type SchoolHandler struct {
	db *sql.DB
}

// NewSchoolHandler creates a new SchoolHandler.
func NewSchoolHandler(db *sql.DB) *SchoolHandler {
	return &SchoolHandler{db: db}
}

// ListSchools returns private schools filtered by region, search query, price range, centrality, and facility.
func (h *SchoolHandler) ListSchools(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var where []string
	var args []any

	if region := strings.TrimSpace(q.Get("region")); region != "" && region != "all" {
		where = append(where, "LOWER(s.region) = LOWER(?)")
		args = append(args, region)
	}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		where = append(where, "(LOWER(s.name) LIKE ? OR LOWER(s.address) LIKE ? OR LOWER(s.region) LIKE ?)")
		args = append(args, like, like, like)
	}
	if minPriceStr := strings.TrimSpace(q.Get("min_price")); minPriceStr != "" {
		if minPrice, err := strconv.ParseInt(minPriceStr, 10, 64); err == nil && minPrice >= 0 {
			where = append(where, "s.tuition_max >= ?")
			args = append(args, minPrice)
		}
	}
	if maxPriceStr := strings.TrimSpace(q.Get("max_price")); maxPriceStr != "" {
		if maxPrice, err := strconv.ParseInt(maxPriceStr, 10, 64); err == nil && maxPrice > 0 {
			where = append(where, "s.tuition_min <= ?")
			args = append(args, maxPrice)
		}
	}
	if q.Get("is_central") == "true" || q.Get("is_central") == "1" {
		where = append(where, "s.is_central = 1")
	}
	if facilityStr := strings.TrimSpace(q.Get("facility_id")); facilityStr != "" {
		if fid, err := strconv.ParseInt(facilityStr, 10, 64); err == nil && fid > 0 {
			where = append(where, "EXISTS (SELECT 1 FROM school_facilities sf WHERE sf.school_id = s.id AND sf.facility_id = ?)")
			args = append(args, fid)
		}
	}

	query := `SELECT s.id, s.name, s.region, s.address, s.is_central, s.latitude, s.longitude,
		s.tuition_min, s.tuition_max, s.education_quality, s.advantages, s.description, s.created_at, s.updated_at
		FROM schools s`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	switch q.Get("sort") {
	case "price_asc":
		query += " ORDER BY s.tuition_min ASC, s.id DESC"
	case "price_desc":
		query += " ORDER BY s.tuition_max DESC, s.id DESC"
	case "central":
		query += " ORDER BY s.is_central DESC, s.tuition_min ASC"
	default:
		query += " ORDER BY s.is_central DESC, s.id DESC"
	}

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktablar ro'yxatini olishda xatolik")
		return
	}
	schools, err := scanSchools(rows)
	rows.Close()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktablarni o'qishda xatolik")
		return
	}

	for i := range schools {
		if err := h.hydrateSchool(&schools[i], false); err != nil {
			writeError(w, http.StatusInternalServerError, "Maktab tafsilotlarini o'qishda xatolik")
			return
		}
	}

	writeJSON(w, http.StatusOK, schools)
}

// GetSchool returns detailed school information including facilities, images, and news.
func (h *SchoolHandler) GetSchool(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	school, err := h.fetchSchoolByID(id, true)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Maktab topilmadi")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Maktabni o'qishda xatolik")
		return
	}
	writeJSON(w, http.StatusOK, school)
}

// CompareSchools returns up to 4 requested schools side by side.
func (h *SchoolHandler) CompareSchools(w http.ResponseWriter, r *http.Request) {
	rawIDs := strings.TrimSpace(r.URL.Query().Get("ids"))
	if rawIDs == "" {
		writeJSON(w, http.StatusOK, []models.School{})
		return
	}

	parts := strings.Split(rawIDs, ",")
	seen := make(map[int64]bool)
	var result []models.School
	for _, p := range parts {
		id, err := parseID(p)
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		school, err := h.fetchSchoolByID(id, false)
		if err == nil {
			result = append(result, *school)
		}
		if len(result) >= 4 {
			break
		}
	}
	if result == nil {
		result = []models.School{}
	}
	writeJSON(w, http.StatusOK, result)
}

// ListFacilities returns all available facility categories.
func (h *SchoolHandler) ListFacilities(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`SELECT id, name, icon FROM facilities ORDER BY id ASC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Qulayliklarni olishda xatolik")
		return
	}
	defer rows.Close()

	facilities := []models.Facility{}
	for rows.Next() {
		var f models.Facility
		if err := rows.Scan(&f.ID, &f.Name, &f.Icon); err != nil {
			writeError(w, http.StatusInternalServerError, "Qulayliklarni o'qishda xatolik")
			return
		}
		facilities = append(facilities, f)
	}
	writeJSON(w, http.StatusOK, facilities)
}

// ListNews returns latest school news and tuition price updates.
func (h *SchoolHandler) ListNews(w http.ResponseWriter, r *http.Request) {
	query := `SELECT n.id, n.school_id, COALESCE(s.name, ''), n.title, n.content, n.published_at
		FROM news n
		LEFT JOIN schools s ON s.id = n.school_id`
	var args []any

	if sidStr := strings.TrimSpace(r.URL.Query().Get("school_id")); sidStr != "" {
		if sid, err := parseID(sidStr); err == nil {
			query += " WHERE n.school_id = ?"
			args = append(args, sid)
		}
	}
	query += " ORDER BY n.published_at DESC, n.id DESC LIMIT 50"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Yangiliklarni olishda xatolik")
		return
	}
	defer rows.Close()

	items := []models.NewsItem{}
	for rows.Next() {
		var item models.NewsItem
		var sid sql.NullInt64
		if err := rows.Scan(&item.ID, &sid, &item.SchoolName, &item.Title, &item.Content, &item.PublishedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "Yangiliklarni o'qishda xatolik")
			return
		}
		if sid.Valid {
			v := sid.Int64
			item.SchoolID = &v
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, items)
}

// ListRegions returns distinct regions available in the schools table.
func (h *SchoolHandler) ListRegions(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`SELECT DISTINCT region FROM schools WHERE TRIM(region) != '' ORDER BY region ASC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Hududlarni olishda xatolik")
		return
	}
	defer rows.Close()

	regions := []string{}
	for rows.Next() {
		var reg string
		if err := rows.Scan(&reg); err != nil {
			writeError(w, http.StatusInternalServerError, "Hududlarni o'qishda xatolik")
			return
		}
		regions = append(regions, reg)
	}
	writeJSON(w, http.StatusOK, regions)
}

func (h *SchoolHandler) fetchSchoolByID(id int64, includeNews bool) (*models.School, error) {
	rows, err := h.db.Query(
		`SELECT id, name, region, address, is_central, latitude, longitude,
		 tuition_min, tuition_max, education_quality, advantages, description, created_at, updated_at
		 FROM schools WHERE id = ?`,
		id,
	)
	if err != nil {
		return nil, err
	}
	schools, err := scanSchools(rows)
	rows.Close()
	if err != nil {
		return nil, err
	}
	if len(schools) == 0 {
		return nil, sql.ErrNoRows
	}
	if err := h.hydrateSchool(&schools[0], includeNews); err != nil {
		return nil, err
	}
	return &schools[0], nil
}

func scanSchools(rows *sql.Rows) ([]models.School, error) {
	schools := []models.School{}
	for rows.Next() {
		var s models.School
		var isCentralInt int
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Region, &s.Address, &isCentralInt,
			&s.Latitude, &s.Longitude, &s.TuitionMin, &s.TuitionMax,
			&s.EducationQuality, &s.Advantages, &s.Description,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		s.IsCentral = isCentralInt == 1
		s.Facilities = []models.SchoolFacility{}
		s.Images = []models.SchoolImage{}
		schools = append(schools, s)
	}
	return schools, rows.Err()
}

func (h *SchoolHandler) hydrateSchool(s *models.School, includeNews bool) error {
	fRows, err := h.db.Query(
		`SELECT f.id, f.name, f.icon, sf.details
		 FROM school_facilities sf
		 JOIN facilities f ON f.id = sf.facility_id
		 WHERE sf.school_id = ?
		 ORDER BY f.id ASC`,
		s.ID,
	)
	if err != nil {
		return fmt.Errorf("qulayliklarni yuklash: %w", err)
	}
	for fRows.Next() {
		var sf models.SchoolFacility
		if err := fRows.Scan(&sf.FacilityID, &sf.Name, &sf.Icon, &sf.Details); err != nil {
			fRows.Close()
			return err
		}
		s.Facilities = append(s.Facilities, sf)
	}
	fRows.Close()

	iRows, err := h.db.Query(
		`SELECT id, school_id, image_url, caption, sort_order
		 FROM school_images WHERE school_id = ? ORDER BY sort_order ASC, id ASC`,
		s.ID,
	)
	if err != nil {
		return fmt.Errorf("rasmlarni yuklash: %w", err)
	}
	for iRows.Next() {
		var img models.SchoolImage
		if err := iRows.Scan(&img.ID, &img.SchoolID, &img.ImageURL, &img.Caption, &img.SortOrder); err != nil {
			iRows.Close()
			return err
		}
		s.Images = append(s.Images, img)
	}
	iRows.Close()

	if includeNews {
		nRows, err := h.db.Query(
			`SELECT id, school_id, title, content, published_at
			 FROM news WHERE school_id = ? ORDER BY published_at DESC, id DESC`,
			s.ID,
		)
		if err != nil {
			return fmt.Errorf("yangiliklarni yuklash: %w", err)
		}
		s.News = []models.NewsItem{}
		for nRows.Next() {
			var n models.NewsItem
			var sid sql.NullInt64
			if err := nRows.Scan(&n.ID, &sid, &n.Title, &n.Content, &n.PublishedAt); err != nil {
				nRows.Close()
				return err
			}
			if sid.Valid {
				v := sid.Int64
				n.SchoolID = &v
			}
			s.News = append(s.News, n)
		}
		nRows.Close()
	}

	return nil
}
