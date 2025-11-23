package usecase

import (
	"github.com/kirmala/23-11-2025/model"
)

type Links interface {
	Create(model.Links) (int64, []StatusResp, error)
	GetGroupStatusPDF(nums []int64) ([]byte, error)
}
