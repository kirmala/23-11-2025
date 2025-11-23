package ram

import (
	"sync"
	"time"

	"github.com/kirmala/23-11-2025/usecase"
)

type Links struct {
	cacheMap   sync.Map
	expiration time.Duration
}

type LinksItem struct {
	Value      usecase.ResourceStatus
	Expiration time.Time
}

func NewLinks(expiration time.Duration) *Links {
	return &Links{cacheMap: sync.Map{}, expiration: expiration}
}

func (l *Links) Set(link string, status usecase.ResourceStatus) {
	l.cacheMap.Store(link, LinksItem{status, time.Now().Add(l.expiration)})
}

func (l *Links) Get(link string) (usecase.ResourceStatus, bool) {
	if val, ok := l.cacheMap.Load(link); ok {
		item := val.(LinksItem)
		if time.Now().Before(item.Expiration) {
			return item.Value, true
		} else {
			l.cacheMap.Delete(link)
		}
	}
	return "", false
}
