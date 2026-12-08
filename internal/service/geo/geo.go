// Package geo holds the (fake) publishing locations a generated site can claim
// to be based in, and the weighted distribution used to pick one.
package geo

import (
	"slices"
	"strings"

	"github.com/greencoda/sample-news-site-generator/internal/service/rng"
)

// Group is a coarse region used for the weighted country distribution.
type Group string

const (
	GroupUS    Group = "US"
	GroupEU    Group = "EU"
	GroupAU    Group = "AU"
	GroupIN    Group = "IN"
	GroupCN    Group = "CN"
	GroupJP    Group = "JP"
	GroupRU    Group = "RU"
	GroupKR    Group = "KR"
	GroupOther Group = "OTHER"
	// GroupExtra holds the countries added after the compact slug code was
	// fixed. Like JP, RU and KR they have weight 0: they are only ever chosen by
	// a site's explicit cc- option. Their cities stay out of the text filler, so
	// no existing site's text changes.
	GroupExtra Group = "EXTRA"
)

// groupOrder and groupWeights define the distribution of publishing locations:
// 40% US, 35% EU, 10% Australia, 5% India, 5% China, 5% anywhere else. Japan, Russia
// and South Korea have weight 0: they are never picked on their own, only when a
// site asks for them (cc-jp, cc-ru, cc-kr), so adding them did not change any
// existing site. The same holds for GroupExtra, which is appended last.
var (
	groupOrder   = []Group{GroupUS, GroupEU, GroupAU, GroupIN, GroupCN, GroupOther, GroupJP, GroupRU, GroupKR, GroupExtra}
	groupWeights = []int{40, 35, 10, 5, 5, 5, 0, 0, 0, 0}
)

// City is a publishing city.
type City struct {
	Name   string
	Native string // optional name in the country's native script
	Region string // state / province, empty if not used in addresses
	TZ     string // IANA time zone
}

// Country describes a publishing country and how addresses/phones look there.
type Country struct {
	Code          string
	Name          string
	Native        string // optional name in the native language
	Lang          string // main spoken language (ISO 639-1)
	Group         Group
	AddressFmt    string // placeholders: {num} {street} {zip} {city} {region}
	PostalFmt     string // N = digit, A = upper-case letter
	PhoneFmt      string // N = digit
	Streets       []string
	StreetsNative []string
	DateFmt       string // optional override of the language's date layout
	Cities        []City
}

// LocalName returns the country name in lang when the country's own language
// is used, otherwise the English name.
func (c Country) LocalName(lang string) string {
	if lang == c.Lang && c.Native != "" {
		return c.Native
	}

	return c.Name
}

// LocalCity returns the city name in lang when a native name is known.
func (c Country) LocalCity(city City, lang string) string {
	if lang == c.Lang && city.Native != "" {
		return city.Native
	}

	return city.Name
}

// LocalStreets returns the street name pool for lang.
func (c Country) LocalStreets(lang string) []string {
	if lang == c.Lang && len(c.StreetsNative) > 0 {
		return c.StreetsNative
	}

	return c.Streets
}

// Address is a fully formatted, fake postal address.
type Address struct {
	Country Country
	City    City
	Line    string
	Phone   string
}

// PickCountry picks a country using the 40/35/10/5/5/5 distribution.
func PickCountry(r *rng.Source) Country {
	group := groupOrder[r.Weighted(groupWeights)]
	pool := byGroup[group]

	return pool[r.Intn(len(pool))]
}

// ByCode finds a country by its ISO code (case-insensitive).
func ByCode(code string) (Country, bool) {
	for _, c := range countries {
		if strings.EqualFold(c.Code, code) {
			return c, true
		}
	}

	return Country{}, false
}

// Countries lists every country a site can be placed in, in definition order.
func Countries() []Country {
	return slices.Clone(countries)
}

// NewAddress builds a deterministic address in the given country.
func NewAddress(r *rng.Source, country Country, lang string) Address {
	city := rng.Pick(r, country.Cities)
	street := rng.Pick(r, country.LocalStreets(lang))

	line := strings.NewReplacer(
		"{num}", itoa(r.Range(1, 240)),
		"{street}", street,
		"{zip}", fill(r, country.PostalFmt),
		"{city}", country.LocalCity(city, lang),
		"{region}", city.Region,
	).Replace(country.AddressFmt)

	return Address{
		Country: country,
		City:    city,
		Line:    strings.TrimSpace(line),
		Phone:   fill(r, country.PhoneFmt),
	}
}

// AllCityNames lists every city name (Latin script), used as "place" filler in
// generated text.
func AllCityNames() []string {
	return allCityNames
}

// AllTimeZones lists every IANA time zone used by any city.
func AllTimeZones() []string {
	return allTimeZones
}

var (
	allTimeZones []string
	byGroup      = map[Group][]Country{}
	allCityNames []string
)

func init() {
	for _, c := range countries {
		byGroup[c.Group] = append(byGroup[c.Group], c)

		for _, city := range c.Cities {
			if c.Group != GroupExtra {
				allCityNames = append(allCityNames, city.Name)
			}

			if !slices.Contains(allTimeZones, city.TZ) {
				allTimeZones = append(allTimeZones, city.TZ)
			}
		}
	}
}

func fill(r *rng.Source, format string) string {
	var b strings.Builder

	for _, ch := range format {
		switch ch {
		case 'N':
			b.WriteByte(byte('0' + r.Intn(10)))
		case 'A':
			b.WriteByte(byte('A' + r.Intn(26)))
		default:
			b.WriteRune(ch)
		}
	}

	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var buf [8]byte

	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}

	return string(buf[i:])
}

const (
	dateEnUS = "January 2, 2006"
	dateEnIN = "2 January 2006"
	dateEnJP = "2006/01/02"
	dateEnKR = "2006.01.02"
)

// coreCountries are the countries defined before the world list. Their order is
// part of every existing compact slug code.
var coreCountries = []Country{
	// ---- United States ----
	{
		Code: "US", Name: "United States", Lang: "en", Group: GroupUS, DateFmt: dateEnUS,
		AddressFmt: "{num} {street}, {city}, {region} {zip}", PostalFmt: "NNNNN", PhoneFmt: "+1 (NNN) NNN-NNNN",
		Streets: []string{"Main Street", "Oak Avenue", "Market Street", "Maple Drive", "Broadway", "Elm Street", "Washington Avenue", "Lakeview Road"},
		Cities: []City{
			{Name: "New York", Region: "NY", TZ: "America/New_York"},
			{Name: "Los Angeles", Region: "CA", TZ: "America/Los_Angeles"},
			{Name: "Chicago", Region: "IL", TZ: "America/Chicago"},
			{Name: "Houston", Region: "TX", TZ: "America/Chicago"},
			{Name: "Seattle", Region: "WA", TZ: "America/Los_Angeles"},
			{Name: "Boston", Region: "MA", TZ: "America/New_York"},
			{Name: "Austin", Region: "TX", TZ: "America/Chicago"},
			{Name: "Denver", Region: "CO", TZ: "America/Denver"},
			{Name: "Miami", Region: "FL", TZ: "America/New_York"},
			{Name: "Atlanta", Region: "GA", TZ: "America/New_York"},
			{Name: "Portland", Region: "OR", TZ: "America/Los_Angeles"},
			{Name: "Nashville", Region: "TN", TZ: "America/Chicago"},
		},
	},

	// ---- European Union ----
	{
		Code: "DE", Name: "Germany", Native: "Deutschland", Lang: "de", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {zip} {city}", PostalFmt: "NNNNN", PhoneFmt: "+49 NN NNNNNNNN",
		Streets: []string{"Hauptstraße", "Bahnhofstraße", "Gartenweg", "Schillerstraße", "Goethestraße", "Lindenallee"},
		Cities: []City{
			{Name: "Berlin", TZ: "Europe/Berlin"}, {Name: "Munich", Native: "München", TZ: "Europe/Berlin"},
			{Name: "Hamburg", TZ: "Europe/Berlin"}, {Name: "Cologne", Native: "Köln", TZ: "Europe/Berlin"},
			{Name: "Frankfurt", TZ: "Europe/Berlin"},
		},
	},
	{
		Code: "FR", Name: "France", Native: "France", Lang: "fr", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {zip} {city}", PostalFmt: "NNNNN", PhoneFmt: "+33 N NN NN NN NN",
		Streets: []string{"Rue de la Paix", "Avenue Victor Hugo", "Rue du Marché", "Boulevard Saint-Michel", "Rue des Lilas"},
		Cities: []City{
			{Name: "Paris", TZ: "Europe/Paris"}, {Name: "Lyon", TZ: "Europe/Paris"},
			{Name: "Marseille", TZ: "Europe/Paris"}, {Name: "Toulouse", TZ: "Europe/Paris"},
		},
	},
	{
		Code: "ES", Name: "Spain", Native: "España", Lang: "es", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street}, {num}, {zip} {city}", PostalFmt: "NNNNN", PhoneFmt: "+34 NNN NN NN NN",
		Streets: []string{"Calle Mayor", "Avenida de la Constitución", "Calle del Sol", "Paseo del Prado", "Calle Alcalá"},
		Cities: []City{
			{Name: "Madrid", TZ: "Europe/Madrid"}, {Name: "Barcelona", TZ: "Europe/Madrid"},
			{Name: "Valencia", TZ: "Europe/Madrid"}, {Name: "Seville", Native: "Sevilla", TZ: "Europe/Madrid"},
		},
	},
	{
		Code: "IT", Name: "Italy", Native: "Italia", Lang: "it", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {zip} {city}", PostalFmt: "NNNNN", PhoneFmt: "+39 NNN NNN NNNN",
		Streets: []string{"Via Roma", "Corso Italia", "Via Garibaldi", "Via Dante", "Piazza del Mercato"},
		Cities: []City{
			{Name: "Rome", Native: "Roma", TZ: "Europe/Rome"}, {Name: "Milan", Native: "Milano", TZ: "Europe/Rome"},
			{Name: "Turin", Native: "Torino", TZ: "Europe/Rome"}, {Name: "Naples", Native: "Napoli", TZ: "Europe/Rome"},
		},
	},
	{
		Code: "NL", Name: "Netherlands", Native: "Nederland", Lang: "nl", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {zip} {city}", PostalFmt: "NNNN AA", PhoneFmt: "+31 N NNNNNNNN",
		Streets: []string{"Kerkstraat", "Stationsweg", "Hoofdstraat", "Dorpsstraat", "Prinsengracht"},
		Cities: []City{
			{Name: "Amsterdam", TZ: "Europe/Amsterdam"}, {Name: "Rotterdam", TZ: "Europe/Amsterdam"},
			{Name: "Utrecht", TZ: "Europe/Amsterdam"},
		},
	},
	{
		Code: "PL", Name: "Poland", Native: "Polska", Lang: "pl", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {zip} {city}", PostalFmt: "NN-NNN", PhoneFmt: "+48 NNN NNN NNN",
		Streets: []string{"ul. Długa", "ul. Kwiatowa", "ul. Główna", "ul. Piękna", "ul. Słoneczna"},
		Cities: []City{
			{Name: "Warsaw", Native: "Warszawa", TZ: "Europe/Warsaw"}, {Name: "Kraków", TZ: "Europe/Warsaw"},
			{Name: "Gdańsk", TZ: "Europe/Warsaw"},
		},
	},
	{
		Code: "SE", Name: "Sweden", Native: "Sverige", Lang: "sv", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {zip} {city}", PostalFmt: "NNN NN", PhoneFmt: "+46 NN NNN NN NN",
		Streets: []string{"Storgatan", "Drottninggatan", "Kungsgatan", "Skolgatan", "Parkvägen"},
		Cities: []City{
			{Name: "Stockholm", TZ: "Europe/Stockholm"}, {Name: "Gothenburg", Native: "Göteborg", TZ: "Europe/Stockholm"},
			{Name: "Malmö", TZ: "Europe/Stockholm"},
		},
	},
	{
		Code: "IE", Name: "Ireland", Lang: "en", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {city}, {zip}", PostalFmt: "ANN ANNN", PhoneFmt: "+353 N NNN NNNN",
		Streets: []string{"Main Street", "Church Road", "Quay Street", "Castle Street", "Bridge Street"},
		Cities: []City{
			{Name: "Dublin", TZ: "Europe/Dublin"}, {Name: "Cork", TZ: "Europe/Dublin"},
			{Name: "Galway", TZ: "Europe/Dublin"},
		},
	},
	{
		Code: "PT", Name: "Portugal", Native: "Portugal", Lang: "pt", Group: GroupEU, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {zip} {city}", PostalFmt: "NNNN-NNN", PhoneFmt: "+351 NNN NNN NNN",
		Streets: []string{"Rua da Liberdade", "Avenida Central", "Rua das Flores", "Rua do Comércio"},
		Cities: []City{
			{Name: "Lisbon", Native: "Lisboa", TZ: "Europe/Lisbon"}, {Name: "Porto", TZ: "Europe/Lisbon"},
		},
	},

	// ---- Australia ----
	{
		Code: "AU", Name: "Australia", Lang: "en", Group: GroupAU, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {city} {region} {zip}", PostalFmt: "NNNN", PhoneFmt: "+61 N NNNN NNNN",
		Streets: []string{"George Street", "Collins Street", "Queen Street", "King William Street", "Hay Street"},
		Cities: []City{
			{Name: "Sydney", Region: "NSW", TZ: "Australia/Sydney"}, {Name: "Melbourne", Region: "VIC", TZ: "Australia/Melbourne"},
			{Name: "Brisbane", Region: "QLD", TZ: "Australia/Brisbane"}, {Name: "Perth", Region: "WA", TZ: "Australia/Perth"},
			{Name: "Adelaide", Region: "SA", TZ: "Australia/Adelaide"}, {Name: "Canberra", Region: "ACT", TZ: "Australia/Sydney"},
		},
	},

	// ---- India ----
	{
		Code: "IN", Name: "India", Native: "भारत", Lang: "hi", Group: GroupIN, DateFmt: dateEnIN,
		AddressFmt: "{num}, {street}, {city}, {region} {zip}", PostalFmt: "NNNNNN", PhoneFmt: "+91 NNNNN NNNNN",
		Streets: []string{"MG Road", "Nehru Marg", "Gandhi Road", "Residency Road", "Station Road"},
		Cities: []City{
			{Name: "Mumbai", Region: "Maharashtra", TZ: "Asia/Kolkata"}, {Name: "New Delhi", Region: "Delhi", TZ: "Asia/Kolkata"},
			{Name: "Bengaluru", Region: "Karnataka", TZ: "Asia/Kolkata"}, {Name: "Chennai", Region: "Tamil Nadu", TZ: "Asia/Kolkata"},
			{Name: "Kolkata", Region: "West Bengal", TZ: "Asia/Kolkata"}, {Name: "Hyderabad", Region: "Telangana", TZ: "Asia/Kolkata"},
		},
	},

	// ---- China ----
	{
		Code: "CN", Name: "China", Native: "中国", Lang: "zh", Group: GroupCN, DateFmt: dateEnUS,
		AddressFmt: "{num} {street}, {city}, {zip}", PostalFmt: "NNNNNN", PhoneFmt: "+86 NNN NNNN NNNN",
		Streets:       []string{"Jianguo Road", "Zhongshan Road", "Renmin Road", "Jiefang Road", "Changan Avenue"},
		StreetsNative: []string{"建国路", "中山路", "人民路", "解放路", "长安街"},
		Cities: []City{
			{Name: "Beijing", Native: "北京", TZ: "Asia/Shanghai"}, {Name: "Shanghai", Native: "上海", TZ: "Asia/Shanghai"},
			{Name: "Shenzhen", Native: "深圳", TZ: "Asia/Shanghai"}, {Name: "Guangzhou", Native: "广州", TZ: "Asia/Shanghai"},
			{Name: "Chengdu", Native: "成都", TZ: "Asia/Shanghai"}, {Name: "Hangzhou", Native: "杭州", TZ: "Asia/Shanghai"},
		},
	},

	// ---- Everywhere else ----
	{
		Code: "CA", Name: "Canada", Lang: "en", Group: GroupOther, DateFmt: dateEnUS,
		AddressFmt: "{num} {street}, {city}, {region} {zip}", PostalFmt: "ANA NAN", PhoneFmt: "+1 (NNN) NNN-NNNN",
		Streets: []string{"King Street", "Yonge Street", "Granville Street", "Rue Sainte-Catherine"},
		Cities: []City{
			{Name: "Toronto", Region: "ON", TZ: "America/Toronto"}, {Name: "Vancouver", Region: "BC", TZ: "America/Vancouver"},
			{Name: "Montréal", Region: "QC", TZ: "America/Toronto"},
		},
	},
	{
		Code: "BR", Name: "Brazil", Native: "Brasil", Lang: "pt", Group: GroupOther, DateFmt: dateEnIN,
		AddressFmt: "{street}, {num} - {city} - {region}, {zip}", PostalFmt: "NNNNN-NNN", PhoneFmt: "+55 NN NNNNN-NNNN",
		Streets: []string{"Rua Augusta", "Avenida Paulista", "Rua das Palmeiras", "Rua do Sol"},
		Cities: []City{
			{Name: "São Paulo", Region: "SP", TZ: "America/Sao_Paulo"}, {Name: "Rio de Janeiro", Region: "RJ", TZ: "America/Sao_Paulo"},
			{Name: "Brasília", Region: "DF", TZ: "America/Sao_Paulo"},
		},
	},
	{
		Code: "MX", Name: "Mexico", Native: "México", Lang: "es", Group: GroupOther, DateFmt: dateEnIN,
		AddressFmt: "{street} {num}, {city}, {region} {zip}", PostalFmt: "NNNNN", PhoneFmt: "+52 NN NNNN NNNN",
		Streets: []string{"Avenida Juárez", "Calle Reforma", "Paseo de la Reforma", "Calle Hidalgo"},
		Cities: []City{
			{Name: "Mexico City", Native: "Ciudad de México", Region: "CDMX", TZ: "America/Mexico_City"},
			{Name: "Guadalajara", Region: "Jalisco", TZ: "America/Mexico_City"},
			{Name: "Monterrey", Region: "Nuevo León", TZ: "America/Monterrey"},
		},
	},
	{
		Code: "ZA", Name: "South Africa", Lang: "en", Group: GroupOther, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {city}, {zip}", PostalFmt: "NNNN", PhoneFmt: "+27 NN NNN NNNN",
		Streets: []string{"Long Street", "Adderley Street", "Vilakazi Street", "Main Road"},
		Cities: []City{
			{Name: "Cape Town", TZ: "Africa/Johannesburg"}, {Name: "Johannesburg", TZ: "Africa/Johannesburg"},
			{Name: "Durban", TZ: "Africa/Johannesburg"},
		},
	},
	{
		Code: "AE", Name: "United Arab Emirates", Lang: "en", Group: GroupOther, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {city}", PostalFmt: "", PhoneFmt: "+971 N NNN NNNN",
		Streets: []string{"Sheikh Zayed Road", "Al Wasl Road", "Corniche Road"},
		Cities: []City{
			{Name: "Dubai", TZ: "Asia/Dubai"}, {Name: "Abu Dhabi", TZ: "Asia/Dubai"},
		},
	},
	{
		Code: "NZ", Name: "New Zealand", Lang: "en", Group: GroupOther, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {city} {zip}", PostalFmt: "NNNN", PhoneFmt: "+64 N NNN NNNN",
		Streets: []string{"Queen Street", "Lambton Quay", "Cuba Street", "Colombo Street"},
		Cities: []City{
			{Name: "Auckland", TZ: "Pacific/Auckland"}, {Name: "Wellington", TZ: "Pacific/Auckland"},
		},
	},
	{
		Code: "SG", Name: "Singapore", Lang: "en", Group: GroupOther, DateFmt: dateEnIN,
		AddressFmt: "{num} {street}, {city} {zip}", PostalFmt: "NNNNNN", PhoneFmt: "+65 NNNN NNNN",
		Streets: []string{"Orchard Road", "Robinson Road", "Beach Road", "North Bridge Road"},
		Cities: []City{
			{Name: "Singapore", TZ: "Asia/Singapore"},
		},
	},
	// ---- Japan (selectable only, see groupWeights) ----
	{
		Code: "JP", Name: "Japan", Native: "日本", Lang: "ja", Group: GroupJP, DateFmt: dateEnJP,
		AddressFmt: "{num} {street}, {city} {zip}", PostalFmt: "NNN-NNNN", PhoneFmt: "+81 NN NNNN NNNN",
		Streets:       []string{"Sakura-dori", "Chuo-dori", "Meiji-dori", "Showa-dori", "Ginza Street"},
		StreetsNative: []string{"桜通り", "中央通り", "明治通り", "昭和通り", "銀座通り"},
		Cities: []City{
			{Name: "Tokyo", Native: "東京", TZ: "Asia/Tokyo"}, {Name: "Osaka", Native: "大阪", TZ: "Asia/Tokyo"},
			{Name: "Kyoto", Native: "京都", TZ: "Asia/Tokyo"}, {Name: "Yokohama", Native: "横浜", TZ: "Asia/Tokyo"},
			{Name: "Nagoya", Native: "名古屋", TZ: "Asia/Tokyo"}, {Name: "Sapporo", Native: "札幌", TZ: "Asia/Tokyo"},
			{Name: "Fukuoka", Native: "福岡", TZ: "Asia/Tokyo"},
		},
	},
	// ---- Russia (selectable only, see groupWeights) ----
	{
		Code: "RU", Name: "Russia", Native: "Россия", Lang: "ru", Group: GroupRU, DateFmt: dateEnIN,
		AddressFmt: "{street}, {num}, {city}, {zip}", PostalFmt: "NNNNNN", PhoneFmt: "+7 NNN NNN-NN-NN",
		Streets:       []string{"Tverskaya Street", "Nevsky Prospect", "Arbat Street", "Lenin Street", "Sadovaya Street"},
		StreetsNative: []string{"Тверская улица", "Невский проспект", "улица Арбат", "улица Ленина", "Садовая улица"},
		Cities: []City{
			{Name: "Moscow", Native: "Москва", TZ: "Europe/Moscow"}, {Name: "Saint Petersburg", Native: "Санкт-Петербург", TZ: "Europe/Moscow"},
			{Name: "Kazan", Native: "Казань", TZ: "Europe/Moscow"}, {Name: "Nizhny Novgorod", Native: "Нижний Новгород", TZ: "Europe/Moscow"},
			{Name: "Yekaterinburg", Native: "Екатеринбург", TZ: "Asia/Yekaterinburg"}, {Name: "Novosibirsk", Native: "Новосибирск", TZ: "Asia/Novosibirsk"},
		},
	},

	// ---- South Korea (selectable only, see groupWeights) ----
	{
		Code: "KR", Name: "South Korea", Native: "대한민국", Lang: "ko", Group: GroupKR, DateFmt: dateEnKR,
		AddressFmt: "{num} {street}, {city} {zip}", PostalFmt: "NNNNN", PhoneFmt: "+82 NN NNNN NNNN",
		Streets:       []string{"Sejong-daero", "Teheran-ro", "Gangnam-daero", "Jong-ro", "Hangang-daero"},
		StreetsNative: []string{"세종대로", "테헤란로", "강남대로", "종로", "한강대로"},
		Cities: []City{
			{Name: "Seoul", Native: "서울", TZ: "Asia/Seoul"}, {Name: "Busan", Native: "부산", TZ: "Asia/Seoul"},
			{Name: "Incheon", Native: "인천", TZ: "Asia/Seoul"}, {Name: "Daegu", Native: "대구", TZ: "Asia/Seoul"},
			{Name: "Daejeon", Native: "대전", TZ: "Asia/Seoul"}, {Name: "Gwangju", Native: "광주", TZ: "Asia/Seoul"},
		},
	},
}
