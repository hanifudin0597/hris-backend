package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestNewPagination_Defaults(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/", nil)

	p := NewPagination(c)

	if p.Page != 1 {
		t.Errorf("Expected page 1, got %d", p.Page)
	}
	if p.Limit != 10 {
		t.Errorf("Expected limit 10, got %d", p.Limit)
	}
}

func TestNewPagination_CustomValues(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=3&limit=25", nil)

	p := NewPagination(c)

	if p.Page != 3 {
		t.Errorf("Expected page 3, got %d", p.Page)
	}
	if p.Limit != 25 {
		t.Errorf("Expected limit 25, got %d", p.Limit)
	}
}

func TestNewPagination_MaxLimit(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=1&limit=200", nil)

	p := NewPagination(c)

	if p.Limit != 100 {
		t.Errorf("Expected limit to be capped at 100, got %d", p.Limit)
	}
}

func TestNewPagination_Offset(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=3&limit=10", nil)

	p := NewPagination(c)

	// Offset should be (page-1) * limit = (3-1) * 10 = 20
	if p.Offset != 20 {
		t.Errorf("Expected offset 20, got %d", p.Offset)
	}
}

func TestPagination_SetTotal(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=1&limit=10", nil)

	p := NewPagination(c)
	p.SetTotal(55)

	if p.Total != 55 {
		t.Errorf("Expected total 55, got %d", p.Total)
	}
}

func TestPagination_GetMeta(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=2&limit=10", nil)

	p := NewPagination(c)
	p.SetTotal(55)

	meta := p.GetMeta()

	if meta.Page != 2 {
		t.Errorf("Expected page 2, got %d", meta.Page)
	}
	if meta.Limit != 10 {
		t.Errorf("Expected limit 10, got %d", meta.Limit)
	}
	if meta.Total != 55 {
		t.Errorf("Expected total 55, got %d", meta.Total)
	}
	// 55 / 10 = 5.5, ceil = 6
	if meta.TotalPages != 6 {
		t.Errorf("Expected total pages 6, got %d", meta.TotalPages)
	}
}

func TestPagination_HasNextPage(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=1&limit=10", nil)

	p := NewPagination(c)
	p.SetTotal(55)

	if !p.HasNextPage() {
		t.Error("Expected HasNextPage true for page 1 of 6")
	}
}

func TestPagination_HasPrevPage(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/?page=1&limit=10", nil)

	p := NewPagination(c)

	if p.HasPrevPage() {
		t.Error("Expected HasPrevPage false for page 1")
	}

	// Test page 2
	c.Request, _ = http.NewRequest("GET", "/?page=2&limit=10", nil)
	p2 := NewPagination(c)

	if !p2.HasPrevPage() {
		t.Error("Expected HasPrevPage true for page 2")
	}
}
