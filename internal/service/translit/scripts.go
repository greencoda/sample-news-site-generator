package translit

import "strings"

// vowelIndex orders the five vowels the way the tables below list them.
func vowelIndex(v byte) int { return strings.IndexByte("aiueo", v) }

// ---- Japanese (katakana) ----------------------------------------------------

// kanaRows lists, per consonant, the syllables for a i u e o.
var kanaRows = map[string][5]string{
	"":   {"ア", "イ", "ウ", "エ", "オ"},
	"k":  {"カ", "キ", "ク", "ケ", "コ"},
	"s":  {"サ", "シ", "ス", "セ", "ソ"},
	"t":  {"タ", "ティ", "トゥ", "テ", "ト"},
	"n":  {"ナ", "ニ", "ヌ", "ネ", "ノ"},
	"h":  {"ハ", "ヒ", "フ", "ヘ", "ホ"},
	"m":  {"マ", "ミ", "ム", "メ", "モ"},
	"y":  {"ヤ", "イ", "ユ", "エ", "ヨ"},
	"r":  {"ラ", "リ", "ル", "レ", "ロ"},
	"l":  {"ラ", "リ", "ル", "レ", "ロ"},
	"w":  {"ワ", "ウィ", "ウ", "ウェ", "ウォ"},
	"g":  {"ガ", "ギ", "グ", "ゲ", "ゴ"},
	"z":  {"ザ", "ジ", "ズ", "ゼ", "ゾ"},
	"d":  {"ダ", "ディ", "ドゥ", "デ", "ド"},
	"b":  {"バ", "ビ", "ブ", "ベ", "ボ"},
	"p":  {"パ", "ピ", "プ", "ペ", "ポ"},
	"f":  {"ファ", "フィ", "フ", "フェ", "フォ"},
	"v":  {"ヴァ", "ヴィ", "ヴ", "ヴェ", "ヴォ"},
	"j":  {"ジャ", "ジ", "ジュ", "ジェ", "ジョ"},
	"sh": {"シャ", "シ", "シュ", "シェ", "ショ"},
	"ch": {"チャ", "チ", "チュ", "チェ", "チョ"},
	"th": {"サ", "シ", "ス", "セ", "ソ"},
}

// kanaDead is the kana for a consonant without a vowel (the usual "u", "o" or "n").
var kanaDead = map[string]string{
	"k": "ク", "s": "ス", "t": "ト", "n": "ン", "h": "フ", "m": "ム", "y": "イ", "r": "ル", "l": "ル",
	"w": "ウ", "g": "グ", "z": "ズ", "d": "ド", "b": "ブ", "p": "プ", "f": "フ", "v": "ブ", "j": "ジ",
	"sh": "シュ", "ch": "チ", "th": "ス",
}

func katakana(units []unit) string {
	var b strings.Builder

	for _, u := range units {
		if u.double && u.vowel != 0 {
			b.WriteString("ッ")
		}

		if u.vowel == 0 {
			b.WriteString(kanaDead[u.cons])

			continue
		}

		b.WriteString(kanaRows[u.cons][vowelIndex(u.vowel)])

		if u.long {
			b.WriteString("ー")
		}
	}

	return b.String()
}

// ---- Hindi (Devanagari) -----------------------------------------------------

var devaConsonants = map[string]string{
	"k": "क", "g": "ग", "j": "ज", "t": "ट", "d": "ड", "n": "न", "p": "प", "f": "फ", "b": "ब", "m": "म",
	"y": "य", "r": "र", "l": "ल", "v": "व", "w": "व", "s": "स", "h": "ह", "z": "ज़",
	"sh": "श", "ch": "च", "th": "थ",
}

// devaVowels are the independent vowel letters and the matras (a i u e o); a
// short "a" is the consonant's inherent vowel and needs no matra.
var (
	devaIndependent     = [5]string{"अ", "इ", "उ", "ए", "ओ"}
	devaIndependentLong = [5]string{"आ", "ई", "ऊ", "ई", "ऊ"}
	devaMatra           = [5]string{"", "ि", "ु", "े", "ो"}
	devaMatraLong       = [5]string{"ा", "ी", "ू", "ी", "ू"}
)

func devanagari(units []unit) string {
	var b strings.Builder

	for i, u := range units {
		idx := -1
		if u.vowel != 0 {
			idx = vowelIndex(u.vowel)
		}

		if u.cons == "" {
			if u.long {
				b.WriteString(devaIndependentLong[idx])
			} else {
				b.WriteString(devaIndependent[idx])
			}

			continue
		}

		b.WriteString(devaConsonants[u.cons])

		switch {
		case idx >= 0 && u.long:
			b.WriteString(devaMatraLong[idx])
		case idx >= 0:
			b.WriteString(devaMatra[idx])
		case i+1 < len(units) && units[i+1].cons != "":
			b.WriteString("्") // halant joins the consonant to the next one
		}
	}

	return b.String()
}

// ---- Chinese (hanzi) --------------------------------------------------------

// hanziRows lists, per consonant, the characters for the syllables a i u e o.
var hanziRows = map[string][5]string{
	"":   {"阿", "伊", "乌", "埃", "奥"},
	"b":  {"巴", "比", "布", "贝", "博"},
	"k":  {"卡", "基", "库", "克", "科"},
	"d":  {"达", "迪", "杜", "德", "多"},
	"f":  {"法", "菲", "弗", "费", "福"},
	"g":  {"加", "吉", "古", "格", "戈"},
	"h":  {"哈", "希", "胡", "赫", "霍"},
	"j":  {"贾", "吉", "朱", "杰", "乔"},
	"l":  {"拉", "利", "卢", "勒", "洛"},
	"m":  {"马", "米", "穆", "梅", "莫"},
	"n":  {"纳", "尼", "努", "内", "诺"},
	"p":  {"帕", "皮", "普", "佩", "波"},
	"r":  {"拉", "里", "鲁", "雷", "罗"},
	"s":  {"萨", "西", "苏", "塞", "索"},
	"t":  {"塔", "蒂", "图", "特", "托"},
	"v":  {"瓦", "维", "武", "维", "沃"},
	"w":  {"瓦", "威", "伍", "韦", "沃"},
	"y":  {"亚", "伊", "尤", "耶", "约"},
	"z":  {"扎", "齐", "祖", "泽", "佐"},
	"sh": {"沙", "希", "舒", "谢", "肖"},
	"ch": {"查", "奇", "丘", "切", "乔"},
	"th": {"萨", "西", "苏", "瑟", "索"},
}

// hanziDead is the character for a consonant without a vowel.
var hanziDead = map[string]string{
	"b": "布", "k": "克", "d": "德", "f": "夫", "g": "格", "h": "赫", "j": "吉", "l": "尔", "m": "姆",
	"n": "恩", "p": "普", "r": "尔", "s": "斯", "t": "特", "v": "夫", "w": "夫", "y": "伊", "z": "兹",
	"sh": "什", "ch": "奇", "th": "斯",
}

func hanzi(units []unit) string {
	var b strings.Builder

	for _, u := range units {
		if u.vowel == 0 {
			b.WriteString(hanziDead[u.cons])

			continue
		}

		b.WriteString(hanziRows[u.cons][vowelIndex(u.vowel)])
	}

	return b.String()
}

// ---- Russian (Cyrillic) -----------------------------------------------------

// cyrillicRows lists, per consonant, the syllables for a i u e o.
var cyrillicRows = map[string][5]string{
	"":   {"а", "и", "у", "э", "о"},
	"b":  {"ба", "би", "бу", "бе", "бо"},
	"k":  {"ка", "ки", "ку", "ке", "ко"},
	"d":  {"да", "ди", "ду", "де", "до"},
	"f":  {"фа", "фи", "фу", "фе", "фо"},
	"g":  {"га", "ги", "гу", "ге", "го"},
	"h":  {"ха", "хи", "ху", "хе", "хо"},
	"j":  {"джа", "джи", "джу", "дже", "джо"},
	"l":  {"ла", "ли", "лу", "ле", "ло"},
	"m":  {"ма", "ми", "му", "ме", "мо"},
	"n":  {"на", "ни", "ну", "не", "но"},
	"p":  {"па", "пи", "пу", "пе", "по"},
	"r":  {"ра", "ри", "ру", "ре", "ро"},
	"s":  {"са", "си", "су", "се", "со"},
	"t":  {"та", "ти", "ту", "те", "то"},
	"v":  {"ва", "ви", "ву", "ве", "во"},
	"w":  {"ва", "ви", "ву", "ве", "во"},
	"y":  {"я", "йи", "ю", "е", "ё"},
	"z":  {"за", "зи", "зу", "зе", "зо"},
	"sh": {"ша", "ши", "шу", "ше", "шо"},
	"ch": {"ча", "чи", "чу", "че", "чо"},
	"th": {"та", "ти", "ту", "те", "то"},
}

// cyrillicDead is the letter for a consonant without a vowel.
var cyrillicDead = map[string]string{
	"b": "б", "k": "к", "d": "д", "f": "ф", "g": "г", "h": "х", "j": "дж", "l": "л", "m": "м",
	"n": "н", "p": "п", "r": "р", "s": "с", "t": "т", "v": "в", "w": "в", "y": "й", "z": "з",
	"sh": "ш", "ch": "ч", "th": "т",
}

func cyrillic(units []unit) string {
	var b strings.Builder

	for _, u := range units {
		if u.vowel == 0 {
			b.WriteString(cyrillicDead[u.cons])

			continue
		}

		b.WriteString(cyrillicRows[u.cons][vowelIndex(u.vowel)])
	}

	return b.String()
}

// ---- Korean (Hangul) --------------------------------------------------------

// Hangul syllables are composed arithmetically from an initial consonant, a
// vowel and an optional final consonant (jamo indexes in Unicode order).
const (
	hangulBase = 0xAC00

	vowelA  = 0  // ㅏ
	vowelYA = 2  // ㅑ
	vowelE  = 5  // ㅔ
	vowelYE = 7  // ㅖ
	vowelO  = 8  // ㅗ
	vowelWA = 9  // ㅘ
	vowelYO = 12 // ㅛ
	vowelU  = 13 // ㅜ
	vowelWO = 14 // ㅝ
	vowelWE = 15 // ㅞ
	vowelWI = 16 // ㅟ
	vowelYU = 17 // ㅠ
	vowelEU = 18 // ㅡ
	vowelI  = 20 // ㅣ

	finalN = 4  // ㄴ
	finalL = 8  // ㄹ
	finalM = 16 // ㅁ
)

type hangulRow struct {
	initial int
	vowels  [5]int // a i u e o
	dead    int    // vowel written after the consonant when it has none
}

var hangulPlain = [5]int{vowelA, vowelI, vowelU, vowelE, vowelO}

var hangulRows = map[string]hangulRow{
	"":   {11, hangulPlain, vowelEU}, // ㅇ
	"b":  {7, hangulPlain, vowelEU},  // ㅂ
	"k":  {15, hangulPlain, vowelEU}, // ㅋ
	"d":  {3, hangulPlain, vowelEU},  // ㄷ
	"f":  {17, hangulPlain, vowelEU}, // ㅍ
	"g":  {0, hangulPlain, vowelEU},  // ㄱ
	"h":  {18, hangulPlain, vowelEU}, // ㅎ
	"j":  {12, hangulPlain, vowelI},  // ㅈ
	"l":  {5, hangulPlain, vowelEU},  // ㄹ
	"m":  {6, hangulPlain, vowelEU},  // ㅁ
	"n":  {2, hangulPlain, vowelEU},  // ㄴ
	"p":  {17, hangulPlain, vowelEU}, // ㅍ
	"r":  {5, hangulPlain, vowelEU},  // ㄹ
	"s":  {9, hangulPlain, vowelEU},  // ㅅ
	"t":  {16, hangulPlain, vowelEU}, // ㅌ
	"v":  {7, hangulPlain, vowelEU},  // ㅂ
	"z":  {12, hangulPlain, vowelEU}, // ㅈ
	"th": {9, hangulPlain, vowelEU},  // ㅅ
	"ch": {14, hangulPlain, vowelI},  // ㅊ
	"w":  {11, [5]int{vowelWA, vowelWI, vowelU, vowelWE, vowelWO}, vowelU},
	"y":  {11, [5]int{vowelYA, vowelI, vowelYU, vowelYE, vowelYO}, vowelI},
	"sh": {9, [5]int{vowelYA, vowelI, vowelYU, vowelYE, vowelYO}, vowelI},
}

// hangulFinals are the consonants that may close the previous syllable instead
// of getting a syllable of their own ("n" in "garden" -> 가든).
var hangulFinals = map[string]int{"n": finalN, "m": finalM, "l": finalL, "r": finalL}

type syllable struct{ initial, vowel, final int }

func hangul(units []unit) string {
	var syllables []syllable

	for i, u := range units {
		row := hangulRows[u.cons]

		if u.vowel != 0 {
			syllables = append(syllables, syllable{row.initial, row.vowels[vowelIndex(u.vowel)], 0})

			continue
		}

		// A consonant without a vowel closes the previous syllable when it is
		// the last sound or is followed by another consonant.
		final, closes := hangulFinals[u.cons]
		last := len(syllables) - 1

		if closes && last >= 0 && syllables[last].final == 0 && (i == len(units)-1 || units[i+1].cons != "") {
			syllables[last].final = final

			continue
		}

		syllables = append(syllables, syllable{row.initial, row.dead, 0})
	}

	out := make([]rune, len(syllables))
	for i, s := range syllables {
		out[i] = rune(hangulBase + (s.initial*21+s.vowel)*28 + s.final)
	}

	return string(out)
}
