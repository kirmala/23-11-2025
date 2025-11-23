package repository

import "github.com/kirmala/23-11-2025/model"

type Links interface {
	Create(links model.Links) (int64, error)
	Get(num int64) (model.Links, error)
}
