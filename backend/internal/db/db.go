package db

import (
	"database/sql"
	"fmt"

	"maktab-platform/internal/auth"

	_ "modernc.org/sqlite"
)

// Open initializes the SQLite database connection, runs migrations, and seeds demo data.
func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("sqlite ochishda xatolik: %w", err)
	}
	if _, err := conn.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return nil, fmt.Errorf("foreign_keys yoqishda xatolik: %w", err)
	}
	if _, err := conn.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		return nil, fmt.Errorf("WAL rejimini yoqishda xatolik: %w", err)
	}
	if err := migrate(conn); err != nil {
		return nil, fmt.Errorf("migratsiya xatosi: %w", err)
	}
	if err := seedIfEmpty(conn); err != nil {
		return nil, fmt.Errorf("boshlang'ich ma'lumotlarni kiritishda xatolik: %w", err)
	}
	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		full_name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'user',
		region TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS schools (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		region TEXT NOT NULL,
		address TEXT NOT NULL,
		is_central INTEGER NOT NULL DEFAULT 0,
		latitude REAL NOT NULL DEFAULT 0,
		longitude REAL NOT NULL DEFAULT 0,
		tuition_min INTEGER NOT NULL DEFAULT 0,
		tuition_max INTEGER NOT NULL DEFAULT 0,
		education_quality TEXT NOT NULL DEFAULT '',
		advantages TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS facilities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		icon TEXT NOT NULL DEFAULT 'check'
	);

	CREATE TABLE IF NOT EXISTS school_facilities (
		school_id INTEGER NOT NULL,
		facility_id INTEGER NOT NULL,
		details TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (school_id, facility_id),
		FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE,
		FOREIGN KEY (facility_id) REFERENCES facilities(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS school_images (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		school_id INTEGER NOT NULL,
		image_url TEXT NOT NULL,
		caption TEXT NOT NULL DEFAULT '',
		sort_order INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS news (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		school_id INTEGER NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		published_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (school_id) REFERENCES schools(id) ON DELETE SET NULL
	);
	`
	_, err := conn.Exec(schema)
	return err
}

func seedIfEmpty(conn *sql.DB) error {
	var userCount int
	if err := conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount); err != nil {
		return err
	}
	if userCount == 0 {
		adminHash, err := auth.HashPassword("admin123")
		if err != nil {
			return err
		}
		userHash, err := auth.HashPassword("user123")
		if err != nil {
			return err
		}
		if _, err := conn.Exec(
			`INSERT INTO users (full_name, email, password_hash, role, region) VALUES
			('Platforma Admini', 'admin@maktab.uz', ?, 'admin', 'Toshkent - Shayxontohur'),
			('Dilnoza Karimova', 'otaona@maktab.uz', ?, 'user', 'Toshkent - Chilonzor')`,
			adminHash, userHash,
		); err != nil {
			return err
		}
	}

	var schoolCount int
	if err := conn.QueryRow("SELECT COUNT(*) FROM schools").Scan(&schoolCount); err != nil {
		return err
	}
	if schoolCount > 0 {
		return nil
	}

	facilities := []struct {
		name string
		icon string
	}{
		{"Transport xizmati", "bus"},
		{"3 mahal issiq ovqat", "utensils"},
		{"Sport zali va basseyn", "trophy"},
		{"IT va Robototexnika", "cpu"},
		{"Chuqurlashtirilgan ingliz tili", "globe"},
		{"24/7 qo'riqlash va kamera", "shield"},
		{"Tibbiy va psixologik xizmat", "heart"},
		{"San'at va shaxmat to'garaklari", "sparkles"},
	}

	facilityIDs := make([]int64, 0, len(facilities))
	for _, f := range facilities {
		res, err := conn.Exec(`INSERT INTO facilities (name, icon) VALUES (?, ?)`, f.name, f.icon)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		facilityIDs = append(facilityIDs, id)
	}

	type seedSchool struct {
		name             string
		region           string
		address          string
		isCentral        int
		lat              float64
		lng              float64
		tuitionMin       int64
		tuitionMax       int64
		educationQuality string
		advantages       string
		description      string
		facilityIndices  []int
		images           []struct {
			url     string
			caption string
		}
	}

	schools := []seedSchool{
		{
			name:             "Yuksalish Akademiyasi",
			region:           "Toshkent - Shayxontohur",
			address:          "Navoiy shoh ko'chasi, 42-uy (Markaziy metro bekati yaqinida)",
			isCentral:        1,
			lat:              41.3215,
			lng:              69.2489,
			tuitionMin:       4200000,
			tuitionMax:       5800000,
			educationQuality: "Cambridge va milliy dastur uyg'unligi; IELTS tayyorgarlik 9-sinfdan; sinfda max 18 o'quvchi.",
			advantages:       "Shahar markazida qulay transport tuguni, kuchli matematika va IT yo'nalishi, shaffof oylik to'lov.",
			description:      "Yuksalish Akademiyasi zamonaviy sinfxonalar, interaktiv doskalar va har bir o'quvchiga individual yondashuv bilan ajralib turadigan markaziy xususiy maktabdir.",
			facilityIndices:  []int{0, 1, 3, 4, 5, 6},
			images: []struct {
				url     string
				caption string
			}{
				{"/images/school-1.svg", "Yuksalish Akademiyasi asosiy binosi"},
				{"/images/campus-lab.svg", "Zamonaviy IT va robototexnika xonasi"},
			},
		},
		{
			name:             "Nurafshon Ziyo Maktabi",
			region:           "Toshkent - Chilonzor",
			address:          "Bunyodkor ko'chasi, 18-A uy",
			isCentral:        1,
			lat:              41.2858,
			lng:              69.2036,
			tuitionMin:       2900000,
			tuitionMax:       3900000,
			educationQuality: "Davlat ta'lim standarti + chuqurlashtirilgan ingliz tili va aniq fanlar; 88% bitiruvchilar grant asosida OTMga kiradi.",
			advantages:       "Hududdagi eng hamyonbop kontrakt narxlari, oilada 2+ farzand uchun 15% chegirma, markaziy lokatsiya.",
			description:      "Chilonzor tumanining markazida joylashgan Nurafshon Ziyo Maktabi oilalar uchun qulay narx va yuqori ta'lim sifatini birlashtiradi.",
			facilityIndices:  []int{1, 4, 5, 7},
			images: []struct {
				url     string
				caption string
			}{
				{"/images/school-2.svg", "Nurafshon Ziyo Maktabi hovlisi va sinfxonalari"},
				{"/images/campus-sport.svg", "Sport va to'garaklar hududi"},
			},
		},
		{
			name:             "Yunusobod STEM Lyceum",
			region:           "Toshkent - Yunusobod",
			address:          "Amir Temur shoh ko'chasi, 108-uy",
			isCentral:        1,
			lat:              41.3512,
			lng:              69.2874,
			tuitionMin:       4800000,
			tuitionMax:       6500000,
			educationQuality: "STEM metodikasi, fizika-kimyo laboratoriyalari, xalqaro olimpiada murabbiylari bilan mashg'ulotlar.",
			advantages:       "Kuchli laboratoriya bazasi, yopiq basseyn va sport kompleksi, maktab avtobusi barcha tumanlardan qatnaydi.",
			description:      "Aniq va tabiiy fanlarga ixtisoslashgan Yunusobod STEM Lyceum o'quvchilarni xalqaro universitetlarga tayyorlaydi.",
			facilityIndices:  []int{0, 1, 2, 3, 4, 5, 6},
			images: []struct {
				url     string
				caption string
			}{
				{"/images/school-3.svg", "Yunusobod STEM Lyceum kampusi"},
				{"/images/campus-lab.svg", "Kimyo va STEM laboratoriyasi"},
			},
		},
		{
			name:             "Mirzo Ulug'bek Smart School",
			region:           "Toshkent - Mirzo Ulug'bek",
			address:          "Buyuk Ipak Yo'li ko'chasi, 65-uy",
			isCentral:        0,
			lat:              41.3304,
			lng:              69.3321,
			tuitionMin:       3500000,
			tuitionMax:       4700000,
			educationQuality: "Ikki tilli (o'zbek va ingliz) ta'lim, har chorakda ota-onalar uchun batafsil progress hisoboti.",
			advantages:       "Yashil va sokin hudud, boy kutubxona, ijodiy to'garaklar va psixologik qo'llab-quvvatlash.",
			description:      "Bolalarning intellektual va ijodiy salohiyatini uyg'un rivojlantirishga qaratilgan zamonaviy ta'lim maskani.",
			facilityIndices:  []int{0, 1, 4, 5, 6, 7},
			images: []struct {
				url     string
				caption string
			}{
				{"/images/school-4.svg", "Mirzo Ulug'bek Smart School binosi"},
				{"/images/campus-sport.svg", "Sog'lomlashtirish va sport zali"},
			},
		},
		{
			name:             "Registon Kelajak Maktabi",
			region:           "Samarqand - Markaz",
			address:          "Universitet xiyoboni, 24-uy",
			isCentral:        1,
			lat:              39.6542,
			lng:              66.9597,
			tuitionMin:       2600000,
			tuitionMax:       3600000,
			educationQuality: "Matematika, ingliz tili va dasturlash chuqur o'qitiladi; tajribali pedagoglar jamoasi.",
			advantages:       "Samarqandning eng markaziy xiyobonida joylashgan, hamyonbop kontrakt va bepul qo'shimcha to'garaklar.",
			description:      "Samarqand shahri markazida joylashgan Registon Kelajak Maktabi zamonaviy bilim va milliy tarbiyani uyg'unlashtiradi.",
			facilityIndices:  []int{1, 3, 4, 5, 7},
			images: []struct {
				url     string
				caption string
			}{
				{"/images/school-5.svg", "Registon Kelajak Maktabi"},
				{"/images/campus-lab.svg", "Kompyuter va robototexnika sinfi"},
			},
		},
		{
			name:             "Yakkasaroy Global Academy",
			region:           "Toshkent - Yakkasaroy",
			address:          "Shota Rustaveli ko'chasi, 53-uy",
			isCentral:        1,
			lat:              41.2794,
			lng:              69.2512,
			tuitionMin:       5200000,
			tuitionMax:       7400000,
			educationQuality: "Pearson Edexcel dasturi, xorijiy til egalari (native speakers) bilan darslar, SAT va IELTS markazi.",
			advantages:       "Xalqaro sertifikatlar, basseyn va tennis korti, individual karyera maslahatchisi.",
			description:      "Xalqaro standartlarga asoslangan ta'lim va yuqori darajadagi infratuzilmaga ega markaziy xususiy maktab.",
			facilityIndices:  []int{0, 1, 2, 3, 4, 5, 6, 7},
			images: []struct {
				url     string
				caption string
			}{
				{"/images/school-6.svg", "Yakkasaroy Global Academy"},
				{"/images/campus-sport.svg", "Basseyn va sport majmuasi"},
			},
		},
	}

	schoolIDs := make([]int64, 0, len(schools))
	for _, s := range schools {
		res, err := conn.Exec(
			`INSERT INTO schools (name, region, address, is_central, latitude, longitude, tuition_min, tuition_max, education_quality, advantages, description)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s.name, s.region, s.address, s.isCentral, s.lat, s.lng, s.tuitionMin, s.tuitionMax, s.educationQuality, s.advantages, s.description,
		)
		if err != nil {
			return err
		}
		schoolID, _ := res.LastInsertId()
		schoolIDs = append(schoolIDs, schoolID)

		for _, idx := range s.facilityIndices {
			if _, err := conn.Exec(
				`INSERT INTO school_facilities (school_id, facility_id, details) VALUES (?, ?, ?)`,
				schoolID, facilityIDs[idx], "Maktab kontraktiga kiritilgan yoki qo'shimcha qulaylik sifatida mavjud",
			); err != nil {
				return err
			}
		}

		for i, img := range s.images {
			if _, err := conn.Exec(
				`INSERT INTO school_images (school_id, image_url, caption, sort_order) VALUES (?, ?, ?, ?)`,
				schoolID, img.url, img.caption, i+1,
			); err != nil {
				return err
			}
		}
	}

	newsItems := []struct {
		schoolID *int64
		title    string
		content  string
	}{
		{
			schoolID: &schoolIDs[1],
			title:    "Nurafshon Ziyo Maktabida yangi o'quv yili uchun chegirmali kontrakt e'lon qilindi",
			content:  "Erta ro'yxatdan o'tgan ota-onalar uchun oylik kontrakt 2 900 000 so'mdan boshlanadi. Bir oiladan ikki farzand o'qisa 15% chegirma taqdim etiladi.",
		},
		{
			schoolID: &schoolIDs[0],
			title:    "Yuksalish Akademiyasida yangi Robototexnika laboratoriyasi ochildi",
			content:  "O'quvchilar uchun zamonaviy 3D printerlar va LEGO Mindstorms to'plamlari bilan jihozlangan IT laboratoriya ishga tushirildi.",
		},
		{
			schoolID: &schoolIDs[2],
			title:    "Yunusobod STEM Lyceum ochiq eshiklar kuni",
			content:  "Har shanba kuni soat 10:00 dan 14:00 gacha ota-onalar maktab sharoitlari, basseyn va laboratoriyalar bilan yaqindan tanishishlari mumkin.",
		},
		{
			schoolID: nil,
			title:    "2026–2027 o'quv yili uchun xususiy maktablar kontrakt narxlari yangilandi",
			content:  "Platformamizdagi barcha xususiy maktablarning joriy oylik kontrakt narxlari va qabul shartlari adminlar tomonidan yangilandi.",
		},
	}

	for _, n := range newsItems {
		if _, err := conn.Exec(
			`INSERT INTO news (school_id, title, content) VALUES (?, ?, ?)`,
			n.schoolID, n.title, n.content,
		); err != nil {
			return err
		}
	}

	return nil
}
