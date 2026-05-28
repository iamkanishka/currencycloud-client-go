package shared

// Pagination is returned on all collection endpoints.
type Pagination struct {
	TotalEntries int    `json:"total_entries"`
	TotalPages   int    `json:"total_pages"`
	CurrentPage  int    `json:"current_page"`
	PerPage      int    `json:"per_page"`
	PreviousPage int    `json:"previous_page"`
	NextPage     int    `json:"next_page"`
	Order        string `json:"order"`
	OrderAscDesc string `json:"order_asc_desc"`
}

// ListOptions holds pagination/ordering parameters accepted by all Find endpoints.
type ListOptions struct {
	Page         int    `form:"page,omitempty"`
	PerPage      int    `form:"per_page,omitempty"`
	Order        string `form:"order,omitempty"`
	OrderAscDesc string `form:"order_asc_desc,omitempty"`
}
