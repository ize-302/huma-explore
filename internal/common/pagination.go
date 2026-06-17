package common

type Pagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

func ComputePaginationMeta(count int, perPage int, page int) *Pagination {
	totalPages := 1
	if count/perPage > 0 {
		totalPages = count / perPage
	}
	return &Pagination{
		Page:       page,
		PerPage:    perPage,
		TotalItems: count,
		TotalPages: totalPages,
	}
}
