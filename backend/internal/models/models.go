package models

// User represents a registered platform user or administrator.
type User struct {
	ID        int64  `json:"id"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Region    string `json:"region"`
	CreatedAt string `json:"created_at"`
}

// Facility describes an amenity/feature offered by private schools.
type Facility struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// SchoolFacility links a facility to a school with optional details.
type SchoolFacility struct {
	FacilityID int64  `json:"facility_id"`
	Name       string `json:"name"`
	Icon       string `json:"icon"`
	Details    string `json:"details"`
}

// SchoolImage represents a gallery image for a school.
type SchoolImage struct {
	ID        int64  `json:"id"`
	SchoolID  int64  `json:"school_id"`
	ImageURL  string `json:"image_url"`
	Caption   string `json:"caption"`
	SortOrder int    `json:"sort_order"`
}

// School represents a private school profile with pricing, location, and quality info.
type School struct {
	ID               int64            `json:"id"`
	Name             string           `json:"name"`
	Region           string           `json:"region"`
	Address          string           `json:"address"`
	IsCentral        bool             `json:"is_central"`
	Latitude         float64          `json:"latitude"`
	Longitude        float64          `json:"longitude"`
	TuitionMin       int64            `json:"tuition_min"`
	TuitionMax       int64            `json:"tuition_max"`
	EducationQuality string           `json:"education_quality"`
	Advantages       string           `json:"advantages"`
	Description      string           `json:"description"`
	CreatedAt        string           `json:"created_at"`
	UpdatedAt        string           `json:"updated_at"`
	Facilities       []SchoolFacility `json:"facilities"`
	Images           []SchoolImage    `json:"images"`
	News             []NewsItem       `json:"news,omitempty"`
}

// NewsItem represents school news or tuition price announcements.
type NewsItem struct {
	ID          int64  `json:"id"`
	SchoolID    *int64 `json:"school_id"`
	SchoolName  string `json:"school_name,omitempty"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	PublishedAt string `json:"published_at"`
}

// RegisterRequest holds user registration payload.
type RegisterRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Region   string `json:"region"`
}

// LoginRequest holds user login payload.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse returns token and authenticated user info.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// UpdateRegionRequest updates user's preferred region.
type UpdateRegionRequest struct {
	Region string `json:"region"`
}

// SchoolFacilityInput defines facility assignment in admin create/update requests.
type SchoolFacilityInput struct {
	FacilityID int64  `json:"facility_id"`
	Details    string `json:"details"`
}

// SchoolUpsertRequest is used by admins to create or update a school.
type SchoolUpsertRequest struct {
	Name             string                `json:"name"`
	Region           string                `json:"region"`
	Address          string                `json:"address"`
	IsCentral        bool                  `json:"is_central"`
	Latitude         float64               `json:"latitude"`
	Longitude        float64               `json:"longitude"`
	TuitionMin       int64                 `json:"tuition_min"`
	TuitionMax       int64                 `json:"tuition_max"`
	EducationQuality string                `json:"education_quality"`
	Advantages       string                `json:"advantages"`
	Description      string                `json:"description"`
	Facilities       []SchoolFacilityInput `json:"facilities"`
}

// AddImageRequest is used by admins to add an image to a school.
type AddImageRequest struct {
	ImageURL  string `json:"image_url"`
	Caption   string `json:"caption"`
	SortOrder int    `json:"sort_order"`
}

// CreateFacilityRequest is used by admins to create a facility type.
type CreateFacilityRequest struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// CreateNewsRequest is used by admins to publish news or tuition updates.
type CreateNewsRequest struct {
	SchoolID *int64 `json:"school_id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}
