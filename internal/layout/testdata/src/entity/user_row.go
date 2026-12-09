package entity

type (
	UserRow struct {
		ID   int64  `db:"id"`
		Name string `json:"name" db:"name"`
	}

	Product struct { // want `entity Product should be declared in product.go`
		ID int64 `json:"id" gorm:"column:id"`
	}
)

func NewUserRow(name string) UserRow { return UserRow{Name: name} }

func NewProduct() Product { return Product{} } // want `constructor NewProduct of entity Product should be declared in product.go`

func (o Order) Paid() bool { return o.ID > 0 } // want `exported method Paid of entity Order should be declared in order.go`

func (u UserRow) name() string { return u.Name }
