package lexicon

// SubKeys are the subsection slugs available under each category, in the same
// order as the label tables below (3 per category, 30 in total).
var SubKeys = map[string][]string{
	"world":      {"europe", "americas", "asia"},
	"local":      {"council", "community", "transport"},
	"business":   {"markets", "startups", "economy"},
	"technology": {"ai", "gadgets", "software"},
	"sports":     {"football", "tennis", "athletics"},
	"culture":    {"music", "film", "art"},
	"health":     {"wellbeing", "medicine", "nutrition"},
	"science":    {"space", "climate", "research"},
	"opinion":    {"editorials", "columns", "letters"},
	"lifestyle":  {"food", "travel", "home"},
}

// subIndex maps "parent/key" to its position in the label tables.
var subIndex = func() map[string]int {
	idx := map[string]int{}
	i := 0

	for _, parent := range CategoryKeys {
		for _, key := range SubKeys[parent] {
			idx[parent+"/"+key] = i
			i++
		}
	}

	return idx
}()

// subLabels holds the localised subsection names per language.
var subLabels = map[string][]string{
	"en": {"Europe", "Americas", "Asia", "Council", "Community", "Transport", "Markets", "Startups", "Economy", "AI", "Gadgets", "Software", "Football", "Tennis", "Athletics", "Music", "Film", "Art", "Wellbeing", "Medicine", "Nutrition", "Space", "Climate", "Research", "Editorials", "Columns", "Letters", "Food", "Travel", "Home"},
	"de": {"Europa", "Amerika", "Asien", "Stadtrat", "Gemeinschaft", "Verkehr", "Märkte", "Start-ups", "Konjunktur", "KI", "Gadgets", "Software", "Fußball", "Tennis", "Leichtathletik", "Musik", "Film", "Kunst", "Wohlbefinden", "Medizin", "Ernährung", "Weltraum", "Klima", "Forschung", "Leitartikel", "Kolumnen", "Leserbriefe", "Essen", "Reisen", "Wohnen"},
	"fr": {"Europe", "Amériques", "Asie", "Conseil municipal", "Communauté", "Transports", "Marchés", "Start-ups", "Conjoncture", "IA", "Gadgets", "Logiciels", "Football", "Tennis", "Athlétisme", "Musique", "Cinéma", "Art", "Bien-être", "Médecine", "Nutrition", "Espace", "Climat", "Recherche", "Éditoriaux", "Chroniques", "Courrier des lecteurs", "Cuisine", "Voyage", "Maison"},
	"es": {"Europa", "América", "Asia", "Ayuntamiento", "Comunidad", "Transporte", "Mercados", "Startups", "Macroeconomía", "IA", "Gadgets", "Software", "Fútbol", "Tenis", "Atletismo", "Música", "Cine", "Arte", "Bienestar", "Medicina", "Nutrición", "Espacio", "Clima", "Investigación", "Editoriales", "Columnas", "Cartas", "Gastronomía", "Viajes", "Hogar"},
	"it": {"Europa", "Americhe", "Asia", "Consiglio comunale", "Comunità", "Trasporti", "Mercati", "Startup", "Macroeconomia", "IA", "Gadget", "Software", "Calcio", "Tennis", "Atletica", "Musica", "Cinema", "Arte", "Benessere", "Medicina", "Alimentazione", "Spazio", "Clima", "Ricerca", "Editoriali", "Rubriche", "Lettere", "Cucina", "Viaggi", "Casa"},
	"nl": {"Europa", "Amerika", "Azië", "Gemeenteraad", "Gemeenschap", "Verkeer", "Markten", "Startups", "Conjunctuur", "AI", "Gadgets", "Software", "Voetbal", "Tennis", "Atletiek", "Muziek", "Film", "Kunst", "Welzijn", "Geneeskunde", "Voeding", "Ruimte", "Klimaat", "Onderzoek", "Commentaren", "Columns", "Lezersbrieven", "Eten", "Reizen", "Wonen"},
	"pl": {"Europa", "Ameryki", "Azja", "Rada miasta", "Społeczność", "Transport", "Rynki", "Startupy", "Makroekonomia", "SI", "Gadżety", "Oprogramowanie", "Piłka nożna", "Tenis", "Lekkoatletyka", "Muzyka", "Film", "Sztuka", "Dobrostan", "Medycyna", "Żywienie", "Kosmos", "Klimat", "Badania", "Komentarze", "Felietony", "Listy", "Jedzenie", "Podróże", "Dom"},
	"sv": {"Europa", "Amerika", "Asien", "Kommunfullmäktige", "Gemenskap", "Trafik", "Marknader", "Startups", "Konjunktur", "AI", "Prylar", "Programvara", "Fotboll", "Tennis", "Friidrott", "Musik", "Film", "Konst", "Välmående", "Medicin", "Kost", "Rymden", "Klimat", "Forskning", "Ledare", "Krönikor", "Insändare", "Mat", "Resor", "Hem"},
	"pt": {"Europa", "Américas", "Ásia", "Câmara municipal", "Comunidade", "Transportes", "Mercados", "Startups", "Macroeconomia", "IA", "Gadgets", "Software", "Futebol", "Ténis", "Atletismo", "Música", "Cinema", "Arte", "Bem-estar", "Medicina", "Nutrição", "Espaço", "Clima", "Investigação", "Editoriais", "Colunas", "Cartas", "Gastronomia", "Viagens", "Casa"},
	"zh": {"欧洲", "美洲", "亚洲", "市政厅", "社区", "交通", "市场", "创业", "宏观经济", "人工智能", "数码", "软件", "足球", "网球", "田径", "音乐", "电影", "艺术", "身心健康", "医学", "营养", "太空", "气候", "研究", "社论", "专栏", "读者来信", "美食", "旅行", "家居"},
	"ja": {"欧州", "米州", "アジア", "市議会", "コミュニティ", "交通", "市場", "スタートアップ", "景気", "AI", "ガジェット", "ソフトウェア", "サッカー", "テニス", "陸上競技", "音楽", "映画", "アート", "ウェルビーイング", "医療", "栄養", "宇宙", "気候", "研究", "社説", "コラム", "投書", "グルメ", "旅行", "住まい"},
	"ru": {"Европа", "Америка", "Азия", "Горсовет", "Сообщество", "Транспорт", "Рынки", "Стартапы", "Экономика", "ИИ", "Гаджеты", "Софт", "Футбол", "Теннис", "Лёгкая атлетика", "Музыка", "Кино", "Искусство", "Здоровый образ жизни", "Медицина", "Питание", "Космос", "Климат", "Исследования", "Редакционные статьи", "Колонки", "Письма", "Еда", "Путешествия", "Дом"},
	"ko": {"유럽", "미주", "아시아", "시의회", "커뮤니티", "교통", "시장", "스타트업", "경기", "AI", "가젯", "소프트웨어", "축구", "테니스", "육상", "음악", "영화", "미술", "웰빙", "의학", "영양", "우주", "기후", "연구", "사설", "칼럼", "독자 편지", "맛집", "여행", "주거"},
	"hi": {"यूरोप", "अमेरिका", "एशिया", "नगर परिषद", "समुदाय", "परिवहन", "बाज़ार", "स्टार्टअप", "अर्थव्यवस्था", "एआई", "गैजेट", "सॉफ़्टवेयर", "फ़ुटबॉल", "टेनिस", "एथलेटिक्स", "संगीत", "फ़िल्म", "कला", "सेहत", "चिकित्सा", "पोषण", "अंतरिक्ष", "जलवायु", "शोध", "संपादकीय", "स्तंभ", "पाठकों के पत्र", "खान-पान", "यात्रा", "घर"},
}

// SubLabel returns the localised label of a subsection, falling back to English.
func (l *Lang) SubLabel(parent, key string) string {
	i, ok := subIndex[parent+"/"+key]
	if !ok {
		return key
	}

	if labels, ok := subLabels[l.Code]; ok && i < len(labels) {
		return labels[i]
	}

	return subLabels["en"][i]
}
