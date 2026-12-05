package entity

type (
	fixtureRow struct {
		ID int64 `db:"id"`
	}
)

func newUserRowFixture() userRow { return userRow{} }

func (u userRow) fixture() fixtureRow { return fixtureRow{ID: u.ID} }
