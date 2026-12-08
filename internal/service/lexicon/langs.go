package lexicon

// langs is populated by the per-language files via register.
var langs = map[string]*Lang{}

func register(l *Lang) {
	langs[l.Code] = l
}

// m is a shorthand for string maps in the word bank literals.
type m = map[string]string
