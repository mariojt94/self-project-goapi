package products

import "time"

//go ga ada class adanya struct
type Product struct {
	ID           string    `json:"id"`
	ProductName  *string   `json:"product_name"` //nullable pake bintang *
	ProductType  *string   `json:"product_type"`
	CreatedDate  time.Time `json:"created_date"`
	ModifiedDate time.Time `json:"modifed_date"`
}

//mirip EF harus ada yg mapping ke nama table di adb asli
func (Product) TableName() string { return "self_project.products" }
