package site

import (
	"github.com/greencoda/confiq"

	"github.com/greencoda/pkg/util/config"
)

type Config struct {
	// HistoryMonths is how far back in time generated sites have content.
	HistoryMonths int `cfg:"historyMonths,default=4"`
	// MaxArticlesPerDay caps the per-site articles per day (a site picks 1, 2, 3, 5 or 10).
	MaxArticlesPerDay int `cfg:"maxArticlesPerDay,default=10"`
	// ArticlesPerPage is the page size of the category / all-news listings.
	ArticlesPerPage int `cfg:"articlesPerPage,default=12"`
	// FeedSize is the number of items in feed.xml.
	FeedSize int `cfg:"feedSize,default=30"`
}

func NewConfig(configSet *confiq.ConfigSet) (*Config, error) {
	return config.LoadConfigFromSetWithPrefix[Config](configSet, "site")
}
