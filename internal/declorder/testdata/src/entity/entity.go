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
