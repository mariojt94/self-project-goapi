package products

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"gorm.io/gorm"
)

// bikin 'class'
type Repo struct {
	db     *pgxpool.Pool // raw query
	dbGorm *gorm.DB      // orm nya
}

// constructor
func NewRepo(dbContext *pgxpool.Pool, gContext *gorm.DB) *Repo {
	return &Repo{db: dbContext, dbGorm: gContext}
}

//repo(langsung ke table), ga perlu interface kalo di go
//nanti pas di service

// pake raw query
// receiver        name   		parameters                   results
func (r Repo) GetProductById(ctx context.Context, Id string) (*Product, error) {
	const query = `SELECT id, product_name, product_type, created_date, modified_date
               FROM self_project.products WHERE id = $1`
	var res Product

	//scan maunya nerima address, makanya pake & semua
	err := r.db.QueryRow(ctx, query, Id).Scan(&res.ID, &res.ProductName, &res.ProductType, &res.CreatedDate, &res.ModifiedDate)

	if err != nil {
		return nil, err // pgx.ErrNoRows when nothing is found
	}

	//& itu ngasi address. berarti ini ya alamat memori nya si res. bukan kopiana value res
	//karena balikan nya pointer *product dia akan balikin value yg ada di pointer alamat itu
	return &res, nil
}

// pake gorm
func (r Repo) GetProductByType(ctx context.Context, ProductType string) (*Product, error) {
	var res Product

	err := r.dbGorm.WithContext(ctx).First(&res, "product_type = ?", ProductType).Error

	if err != nil {
		return nil, err
	}
	return &res, nil
}
