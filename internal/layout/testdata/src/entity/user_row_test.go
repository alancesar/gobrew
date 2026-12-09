package entity

type (
	fixtureRow struct {
		ID int64 `db:"id"`
	}
)

func newUserRowFixture() UserRow { return UserRow{} }

func (u UserRow) fixture() fixtureRow { return fixtureRow{ID: u.ID} }
