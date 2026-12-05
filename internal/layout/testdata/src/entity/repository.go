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

func NewRepository() *Repository { return &Repository{} }

func newUserRowFromID(id int64) userRow { return userRow{ID: id} } // want `constructor newUserRowFromID of entity userRow should be declared in entity.go`

func (r *Repository) Names() []string { return nil }

func (o Order) Paid() bool { return o.ID > 0 } // want `exported method Paid of entity Order should be declared in entity.go`

func (w wrapper) id() int64 { return w.ID }

func lookup() {}
