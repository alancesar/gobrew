package store

type (
	ItemRow struct { // want `entity ItemRow should be declared in package entity`
		ID int64 `db:"id"`
	}

	Repository struct {
		rows []ItemRow
	}
)

func NewRepository() *Repository { return &Repository{} }

func (r *Repository) Count() int { return len(r.rows) }
