package entity

type (
	userRow struct {
		ID   int64  `db:"id"`
		Name string `json:"name" db:"name"`
	}

	Order struct {
		ID int64 `gorm:"primaryKey"`
	}

	Plain struct { // want `type Plain is not an entity and should not be declared in entity.go`
		Name string `json:"name"`
	}

	Status int // want `type Status is not an entity and should not be declared in entity.go`
)

func NewOrder() *Order { return &Order{} }

func newUserRow(name string) userRow { return userRow{Name: name} }

func newPlain() Plain { return Plain{} } // want `constructor newPlain is not a constructor or method of an entity and should not be declared in entity.go`

func (o *Order) Total() int64 { return o.ID }

func (Plain) String() string { return "" } // want `exported method String is not a constructor or method of an entity and should not be declared in entity.go`

func (u userRow) name() string { return u.Name }

func helper() {} // want `unexported function helper is not a constructor or method of an entity and should not be declared in entity.go`
