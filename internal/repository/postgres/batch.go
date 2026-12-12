package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"gobrew/internal/repository/postgres/entity"
	"gobrew/pkg/batch"
)

const (
	selectBatch = `
SELECT id, recipe_id, number, planned_on, brewed_on, packaged_on, completed_on, notes,
       ingredients_bought, starter_ready, estimated_cost_cents, wort_correction
FROM batch`
)

var (
	// ErrUnknownRecipe is returned, wrapped, by [BatchRepository.Create] when
	// no recipe has the batch's recipe ID. It also wraps
	// [batch.ErrInvalidBatch].
	ErrUnknownRecipe = errors.New("unknown recipe")
)

type (
	// BatchRepository stores batches in the batch table.
	BatchRepository struct {
		db *sqlx.DB
	}
)

// NewBatchRepository returns the repository on db.
func NewBatchRepository(db *sqlx.DB) *BatchRepository {
	return &BatchRepository{db: db}
}

// Create stores the batch, ignoring its ID and number, and returns the new ID
// and the next number of its recipe (one more than its highest, from 1). Two
// batches of the same recipe created at once may compute the same number:
// the unique (recipe_id, number) key then rejects the second. It returns an
// error wrapping [ErrUnknownRecipe] when no recipe has the recipe ID.
func (r *BatchRepository) Create(ctx context.Context, b batch.Batch) (id int64, number int, err error) {
	query, args, err := r.db.BindNamed(`
		INSERT INTO batch (recipe_id, number, planned_on, brewed_on, packaged_on, completed_on, notes,
		                   ingredients_bought, starter_ready, estimated_cost_cents, wort_correction)
		SELECT CAST(:recipe_id AS BIGINT), COALESCE(MAX(number), 0) + 1, CAST(:planned_on AS DATE),
		       CAST(:brewed_on AS DATE), CAST(:packaged_on AS DATE), CAST(:completed_on AS DATE),
		       CAST(:notes AS TEXT), CAST(:ingredients_bought AS BOOLEAN),
		       CAST(:starter_ready AS BOOLEAN), CAST(:estimated_cost_cents AS BIGINT),
		       CAST(:wort_correction AS DOUBLE PRECISION)
		FROM batch
		WHERE recipe_id = :recipe_id
		RETURNING id, number`, entity.NewBatch(b))
	if err != nil {
		return 0, 0, fmt.Errorf("bind batch: %w", err)
	}

	row := r.db.QueryRowxContext(ctx, query, args...)
	if err := row.Scan(&id, &number); err != nil {
		if isForeignKeyViolation(err) {
			return 0, 0, fmt.Errorf("insert batch: %w: %w: %d", batch.ErrInvalidBatch, ErrUnknownRecipe, b.RecipeID)
		}

		return 0, 0, fmt.Errorf("insert batch: %w", err)
	}

	return id, number, nil
}

// Get returns the batch with the ID, or an error wrapping
// [usecase.ErrNotFound].
func (r *BatchRepository) Get(ctx context.Context, id int64) (batch.Batch, error) {
	var row entity.Batch
	if err := r.db.GetContext(ctx, &row, selectBatch+" WHERE id = $1", id); err != nil {
		return batch.Batch{}, fmt.Errorf("select batch: %w", notFound(err))
	}

	return row.ToDomain(), nil
}

// List returns every batch, ordered by ID.
func (r *BatchRepository) List(ctx context.Context) ([]batch.Batch, error) {
	return r.list(ctx, selectBatch+" ORDER BY id")
}

// ListByRecipe returns the batches of the recipe, ordered by number.
func (r *BatchRepository) ListByRecipe(ctx context.Context, recipeID int64) ([]batch.Batch, error) {
	return r.list(ctx, selectBatch+" WHERE recipe_id = $1 ORDER BY number", recipeID)
}

// Update replaces the dates, notes, checklist, cost and wort correction
// factor of the batch with the ID of b, or returns an error wrapping
// [usecase.ErrNotFound]. The recipe and number do not change.
func (r *BatchRepository) Update(ctx context.Context, b batch.Batch) error {
	result, err := r.db.NamedExecContext(ctx, `
		UPDATE batch
		SET planned_on = :planned_on, brewed_on = :brewed_on, packaged_on = :packaged_on,
		    completed_on = :completed_on, notes = :notes, ingredients_bought = :ingredients_bought,
		    starter_ready = :starter_ready, estimated_cost_cents = :estimated_cost_cents,
		    wort_correction = :wort_correction, updated_at = now()
		WHERE id = :id`, entity.NewBatch(b))
	if err != nil {
		return fmt.Errorf("update batch: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("update batch: %w", err)
	}

	return nil
}

// Delete removes the batch with the ID, or returns an error wrapping
// [usecase.ErrNotFound].
func (r *BatchRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM batch WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete batch: %w", err)
	}

	if err := affected(result); err != nil {
		return fmt.Errorf("delete batch: %w", err)
	}

	return nil
}

// list returns the batches the query selects.
func (r *BatchRepository) list(ctx context.Context, query string, args ...any) ([]batch.Batch, error) {
	var rows []entity.Batch
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("select batches: %w", err)
	}

	batches := make([]batch.Batch, len(rows))
	for i, row := range rows {
		batches[i] = row.ToDomain()
	}

	return batches, nil
}
