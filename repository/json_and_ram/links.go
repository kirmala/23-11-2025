package jsonAndRam

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"

	"github.com/kirmala/23-11-2025/model"
	"github.com/kirmala/23-11-2025/repository"
)

type Links struct {
	mu      *sync.RWMutex
	num     int64
	storage map[int64]model.Links
	path    string
}

func ensure(path string) error {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
	}
	return nil
}

func NewLinks(path string) (*Links, error) {
	ensure(path)
	newLinksRepo := Links{storage: map[int64]model.Links{}, mu: &sync.RWMutex{}, path: path}

	file, err := os.Open(newLinksRepo.path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	for decoder.More() {
		newLinks := model.Links{}
		if err := decoder.Decode(&newLinks); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		newLinksRepo.storage[newLinks.Num] = newLinks
	}
	file.Close()

	var biggestNum int64 = 0

	for num := range newLinksRepo.storage {
		biggestNum = max(num, biggestNum)
	}

	newLinksRepo.num = biggestNum
	return &newLinksRepo, nil
}

func (l *Links) newNum() int64 {
	return atomic.AddInt64(&l.num, 1)
}

func (l *Links) Create(links model.Links) (int64, error) {
	links.Num = l.newNum()

	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.OpenFile(l.path,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return 0, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	if err := encoder.Encode(links); err != nil {
		return 0, fmt.Errorf("error marshaling links: %w", err)
	}

	l.storage[links.Num] = links
	return links.Num, nil
}

func (l *Links) Get(num int64) (model.Links, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	links, ok := l.storage[num]
	if !ok {
		return model.Links{}, repository.ErrNotFound
	}
	return links, nil
}
