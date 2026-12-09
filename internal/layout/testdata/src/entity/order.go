package entity

type (
	Order struct {
		ID int64 `gorm:"primaryKey"`
	}

	Status int
)

func NewOrder() *Order { return &Order{} }

func (o *Order) Total() int64 { return o.ID }

func (u UserRow) Label() string { return u.Name } // want `exported method Label of entity UserRow should be declared in user_row.go`

func (o Order) status() Status { return Status(o.ID) }

func describe() string { return "" }
