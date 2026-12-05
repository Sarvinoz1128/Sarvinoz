# Xususiy Maktablar Platformasi — Texnik Spetsifikatsiya (SPEC)

## 1. Loyiha maqsadi
Ota-onalar va o'quvchilar uchun hududdagi xususiy maktablarni topish, ularning ustuvor jihatlari, sharoitlari, ta'lim sifati hamda kontrakt narxlarini o'rganish va o'zaro solishtirish imkonini beruvchi qulay va ishonchli veb-platforma yaratish.

---

## 2. Asosiy imkoniyatlar
- **Lokatsiya va hudud bo'yicha topish:** Foydalanuvchi o'z hududini tanlashi va aniq manzil (jumladan, markaziy joylashuv va xarita koordinatalari) bo'yicha maktablarni topishi.
- **Narx bo'yicha qulaylik:** Kontrakt narxlari shaffof ko'rsatilishi va foydalanuvchi byudjetiga mos maktablarni saralash imkoniyati.
- **Qidiruv va filtrlash:** Maktablarni nomi, manzili, hududi, kontrakt narxi va mavjud qulayliklari bo'yicha tez qidirish.
- **Batafsil ma'lumot:** Har bir maktabning ta'lim sifati, sharoitlari, rasmlari, ustuvorliklari va so'nggi yangiliklari bilan tanishish.
- **Solishtirish (Taqqoslash):** Bir nechta xususiy maktabni narx, sharoit, joylashuv va ta'lim sifati bo'yicha yonma-yon solishtirish.

---

## 3. Foydalanuvchi rollari va vakolatlari

### 3.1. Admin
- Platformaga yangi xususiy maktablarni qo'shish, mavjudlarini tahrirlash va boshqarish.
- Maktab sharoitlari va turli qulayliklarni (masalan: transport, ovqatlanish, sport zali, laboratoriya, to'garaklar, xavfsizlik va b.) qo'shish hamda doimiy yangilab borish.
- Maktab rasmlari va ta'lim sifati ko'rsatkichlarini kiritish.
- Barcha xususiy maktablar bo'yicha yangiliklar va kontrakt narx-navolarini e'lon qilish hamda yangilab borish.

### 3.2. Foydalanuvchi
- Platformada ro'yxatdan o'tish, tizimga kirish va shaxsiy kabinet yaratish.
- Shaxsiy kabinetda yoki bosh sahifada o'zining joylashuv hududini tanlash.
- Tanlangan hududdagi barcha xususiy maktablarni ko'rish.
- Maktablarni nomi va manzili bo'yicha qidirish.
- Maktablarning kontrakt narxlari bilan tanishish.
- Maktablarning ta'lim sifati, sharoitlari va rasmlarini o'rganish.
- Tanlangan maktablarni bir-biri bilan solishtirish.

---

## 4. Texnologik stek
- **Backend:** Go (`net/http` yoki yengil router, REST API, parollarni xeshlash va autentifikatsiya)
- **Frontend:** Svelte (komponentga asoslangan tezkor interfeys)
- **Ma'lumotlar bazasi:** SQLite

---

## 5. Ma'lumotlar bazasi tuzilmasi (SQLite)

Quyidagi asosiy jadvallar ko'zda tutiladi:
1. **`users`** — Foydalanuvchilar (`id`, `full_name`, `email`, `password_hash`, `role` [`admin` | `user`], `region`, `created_at`)
2. **`schools`** — Xususiy maktablar (`id`, `name`, `region`, `address`, `is_central`, `latitude`, `longitude`, `tuition_min`, `tuition_max`, `education_quality`, `advantages`, `description`, `created_at`, `updated_at`)
3. **`facilities`** — Qulayliklar katalogi (`id`, `name`, `icon`)
4. **`school_facilities`** — Maktab va qulayliklar bog'lanmasi (`school_id`, `facility_id`, `details`)
5. **`school_images`** — Maktab rasmlari (`id`, `school_id`, `image_url`, `caption`, `sort_order`)
6. **`news`** — Maktablar yangiliklari va narx o'zgarishlari (`id`, `school_id`, `title`, `content`, `published_at`)

---

## 6. API yo'nalishlari (Go Backend)

### Autentifikatsiya va profil
- `POST /api/auth/register` — Ro'yxatdan o'tish
- `POST /api/auth/login` — Tizimga kirish
- `GET /api/me` — Joriy foydalanuvchi ma'lumotlari va hududini olish
- `PUT /api/me/region` — Foydalanuvchi hududini yangilash

### Ommaviy / Foydalanuvchi endpointlari
- `GET /api/schools` — Maktablar ro'yxati (`region`, `q` [nomi/manzili], `min_price`, `max_price`, `is_central`, `facility_id` filtrlari bilan)
- `GET /api/schools/:id` — Maktab haqida to'liq ma'lumot (sharoitlar, rasmlar, narxlar, ta'lim sifati)
- `GET /api/schools/compare?ids=1,2,3` — Maktablarni taqqoslash uchun ma'lumotlar
- `GET /api/facilities` — Mavjud qulayliklar ro'yxati
- `GET /api/news` — Yangiliklar va narx-navo e'lonlari

### Admin endpointlari (faqat `admin` roli uchun)
- `POST /api/admin/schools` — Yangi maktab qo'shish
- `PUT /api/admin/schools/:id` — Maktab ma'lumotlari, sharoitlari va narxlarini yangilash
- `DELETE /api/admin/schools/:id` — Maktabni o'chirish
- `POST /api/admin/schools/:id/images` — Maktab rasmlarini yuklash/qo'shish
- `POST /api/admin/facilities` — Yangi qulaylik turini qo'shish
- `POST /api/admin/news` — Yangilik yoki narx e'lonini qo'shish

---

## 7. Asosiy sahifalar (Svelte Frontend)
1. **Bosh sahifa:** Hudud tanlash, nomi/manzili bo'yicha qidiruv, markaziy va qulay narxli maktablar vitrinasi, so'nggi yangiliklar.
2. **Maktablar katalogi:** Hudud, narx va qulayliklar filtri bilan barcha maktablar ro'yxati.
3. **Maktab sahifasi:** Rasmlar galereyasi, aniq manzil, kontrakt narxlari, ta'lim sifati, sharoitlar va ustuvorliklar.
4. **Solishtirish sahifasi:** Tanlangan 2–4 ta maktabni mezonlar bo'yicha yonma-yon taqqoslash jadvali.
5. **Shaxsiy kabinet:** Foydalanuvchi ma'lumotlari, saqlangan hudud va kirish/ro'yxatdan o'tish formalari.
6. **Admin panel:** Maktablar, qulayliklar, sharoitlar, narxlar va yangiliklarni boshqarish interfeysi.

---

## 8. Dizayn va UI/UX talablari
- **Umumiy uslub:** Zamonaviy, sodda, ishonchli va foydalanishga qulay interfeys.
- **Asosiy ranglar palitrasi:**
  - **Asosiy rang:** Ko'k
  - **Qo'shimcha rang:** Oq
  - **Yordamchi rang:** Och havorang
  - **Tugmalar:** Ko'k (asosiy amallar) va yashil (tasdiqlash / ijobiy amallar)
- **Tipografika:** Sodda, toza va o'qilishi oson shrift (masalan, `Inter` yoki tizimning zamonaviy sans-serif shrifti).
- **4 faslga moslashuvchan rang tizimi:** Asosiy ko'k–oq–och havorang uyg'unligini buzmagan holda, CSS o'zgaruvchilari (`CSS custom properties`) yordamida **Bahor, Yoz, Kuz va Qish** fasllariga mos yumshoq aksent va fon tuslari avtomatik (joriy sana asosida) yoki foydalanuvchi tanlovi bilan moslashadi:
  - *Bahor:* Yangi yashil-havorang aksentlar bilan tetik ko'rinish
  - *Yoz:* Yorqin och havorang va toza oq ohanglar
  - *Kuz:* Iliq neytral qo'shimcha aksentlar bilan uyg'un ko'k-yashil tuslar
  - *Qish:* Salqin muzdek och havorang va tiniq ko'k ohanglar
