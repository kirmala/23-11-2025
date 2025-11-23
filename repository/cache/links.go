package cache

import "github.com/kirmala/23-11-2025/usecase"

type Links interface {
	Set(link string, status usecase.ResourceStatus)
	Get(link string) (usecase.ResourceStatus, bool)
}
