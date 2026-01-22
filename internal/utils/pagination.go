package utils

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Pagination holds pagination parameters
type Pagination struct {
	Page   int   `json:"page"`
	Limit  int   `json:"limit"`
	Offset int   `json:"-"`
	Total  int64 `json:"total"`
}

// DefaultPage is the default page number
const DefaultPage = 1

// DefaultLimit is the default number of items per page
const DefaultLimit = 10

// MaxLimit is the maximum number of items per page
const MaxLimit = 100

// NewPagination creates a new pagination instance from query parameters
func NewPagination(c *gin.Context) *Pagination {
	page := DefaultPage
	limit := DefaultLimit

	if p := c.Query("page"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			page = val
		}
	}

	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			limit = val
		}
	}

	// Enforce maximum limit
	if limit > MaxLimit {
		limit = MaxLimit
	}

	offset := (page - 1) * limit

	return &Pagination{
		Page:   page,
		Limit:  limit,
		Offset: offset,
	}
}

// GetMeta returns pagination metadata
func (p *Pagination) GetMeta() *Meta {
	totalPages := int(math.Ceil(float64(p.Total) / float64(p.Limit)))

	return &Meta{
		Page:       p.Page,
		Limit:      p.Limit,
		Total:      p.Total,
		TotalPages: totalPages,
	}
}

// SetTotal sets the total count
func (p *Pagination) SetTotal(total int64) {
	p.Total = total
}

// HasNextPage returns true if there is a next page
func (p *Pagination) HasNextPage() bool {
	totalPages := int(math.Ceil(float64(p.Total) / float64(p.Limit)))
	return p.Page < totalPages
}

// HasPrevPage returns true if there is a previous page
func (p *Pagination) HasPrevPage() bool {
	return p.Page > 1
}
