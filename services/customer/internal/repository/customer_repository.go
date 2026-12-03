// Package repository digunakan untuk repository pada modul customer
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/hodeifa/hyperlocal-backend/pkg/database"
	"github.com/hodeifa/hyperlocal-backend/services/customer/internal/domain"
)

// CustomerRepository ke data customer
type CustomerRepository struct {
	db *database.DB
}

// NewCustomerRepository membuat instance baru dari CustomerRepository.
func NewCustomerRepository(db *database.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

// UpsertCustomer membuat customer baru atau return yang sudah ada
func (r *CustomerRepository) UpsertCustomer(ctx context.Context, phone string) (*domain.Customer, error) {
	var c domain.Customer
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO customers (phone_number, name, is_active)
		VALUES ($1, '', TRUE)
		ON CONFLICT (phone_number) DO NOTHING
		RETURNING id, phone_number, name, is_active, created_at, updated_at`,
		phone,
	).Scan(&c.ID, &c.Phone, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		// Customer sudah ada, ambil datanya
		return r.FindByPhone(ctx, phone)
	}
	if err != nil {
		return nil, fmt.Errorf("upsert customer: %w", err)
	}
	return &c, nil
}

// FindByPhone mencari customer berdasarkan nomor HP
func (r *CustomerRepository) FindByPhone(ctx context.Context, phone string) (*domain.Customer, error) {
	var c domain.Customer
	err := r.db.Pool.QueryRow(ctx,
		`SELECT id, phone_number, name, is_active, created_at, updated_at 
		 FROM customers WHERE phone_number = $1`, phone,
	).Scan(&c.ID, &c.Phone, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCustomerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find customer: %w", err)
	}
	return &c, nil
}

// FindByID mencari customer berdasarkan ID
func (r *CustomerRepository) FindByID(ctx context.Context, id string) (*domain.Customer, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrCustomerNotFound
	}

	var c domain.Customer
	err = r.db.Pool.QueryRow(ctx,
		`SELECT id, phone_number, name, is_active, created_at, updated_at 
		 FROM customers WHERE id = $1`, uid,
	).Scan(&c.ID, &c.Phone, &c.Name, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCustomerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find customer by id: %w", err)
	}
	return &c, nil
}
