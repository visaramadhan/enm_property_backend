package database

import (
	"sort"

	"enmproperty/backend/models"
)

type memoryLegalRepository struct{ store *Store }

func (r *memoryLegalRepository) All() []*models.LegalPage {
	r.store.mu.RLock()
	items := make([]*models.LegalPage, 0, len(r.store.legalPages))
	for _, item := range r.store.legalPages {
		items = append(items, copyLegalPage(item))
	}
	r.store.mu.RUnlock()

	sort.SliceStable(items, func(i, j int) bool { return items[i].Slug < items[j].Slug })
	return items
}

func (r *memoryLegalRepository) GetBySlug(slug string) (*models.LegalPage, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	item, exists := r.store.legalPages[slug]
	if !exists {
		return nil, ErrNotFound
	}
	return copyLegalPage(item), nil
}

// Create menyisipkan halaman baru tanpa menimpa yang sudah ada (idempoten).
func (r *memoryLegalRepository) Create(page *models.LegalPage) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, exists := r.store.legalPages[page.Slug]; exists {
		return nil
	}
	r.store.legalPages[page.Slug] = copyLegalPage(page)
	return nil
}

// Update menyimpan perubahan judul/isi halaman yang sudah ada.
func (r *memoryLegalRepository) Update(page *models.LegalPage) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, exists := r.store.legalPages[page.Slug]; !exists {
		return ErrNotFound
	}
	r.store.legalPages[page.Slug] = copyLegalPage(page)
	return nil
}
