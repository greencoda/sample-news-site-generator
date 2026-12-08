package lexicon

// kindLabels are the single-section names of flat sites: a plain news stream
// and a company's press releases.
var kindLabels = map[string]map[string]string{
	"en": {"news": "News", "press-releases": "Press releases"},
	"de": {"news": "Nachrichten", "press-releases": "Pressemitteilungen"},
	"fr": {"news": "Actualités", "press-releases": "Communiqués de presse"},
	"es": {"news": "Noticias", "press-releases": "Notas de prensa"},
	"it": {"news": "Notizie", "press-releases": "Comunicati stampa"},
	"nl": {"news": "Nieuws", "press-releases": "Persberichten"},
	"pl": {"news": "Wiadomości", "press-releases": "Komunikaty prasowe"},
	"sv": {"news": "Nyheter", "press-releases": "Pressmeddelanden"},
	"pt": {"news": "Notícias", "press-releases": "Comunicados de imprensa"},
	"zh": {"news": "新闻", "press-releases": "新闻稿"},
	"ja": {"news": "ニュース", "press-releases": "プレスリリース"},
	"ru": {"news": "Новости", "press-releases": "Пресс-релизы"},
	"ko": {"news": "뉴스", "press-releases": "보도자료"},
	"hi": {"news": "समाचार", "press-releases": "प्रेस विज्ञप्तियाँ"},
}
