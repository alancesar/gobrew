package entity

type (
	itemRow struct { // want `entity itemRow should be declared in entity.go`
		ID int64 `db:"id"`
	}

	wrapper struct {
		userRow
	}

	Product struct { // want `entity Product should be declared in entity.go`
		ID int64 `json:"id" gorm:"column:id"`
	}

	Repository struct {
		rows []userRow
	}
)
