package usecase

type ResourceStatus string

const (
	Available    ResourceStatus = "available"
	NotAvailable ResourceStatus = "not_availble"
)

type StatusResp struct {
	Link   string
	Status ResourceStatus
}
