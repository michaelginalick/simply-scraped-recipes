package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/michaelginalick/recipe-app/internal/domain"
)

// ingredientSep and instructionSep are ASCII control characters that cannot
// appear in recipe text, used as GROUP_CONCAT delimiters in recipe.sql.
const (
	ingredientSep  = rune(31) // ASCII unit separator
	instructionSep = rune(30) // ASCII record separator
)

type dbRecipe struct {
	name         string
	sourceURL    string
	scrapedAt    time.Time
	ingredients  []string
	instructions []string
}

// SQLReader reads recipes and jobs from a SQLite database.
type SQLReader struct {
	db *sql.DB
}

// NewSQLReader returns a SQLReader backed by the given database connection.
func NewSQLReader(db *sql.DB) *SQLReader {
	return &SQLReader{db: db}
}

func (r SQLReader) GetRecipe(ctx context.Context, id string) (domain.Recipe, error) {
	var name string
	var sourceURL sql.NullString
	var scrapedAt sql.NullTime
	var ings, insts sql.NullString

	err := r.db.QueryRowContext(ctx, getRecipeQuery, sql.Named("id", id)).Scan(&name, &sourceURL, &scrapedAt, &ings, &insts)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Recipe{}, domain.ErrNotFound
		}
		return domain.Recipe{}, fmt.Errorf("get recipe: %w", err)
	}

	row := dbRecipe{name: name}
	if sourceURL.Valid {
		row.sourceURL = sourceURL.String
	}

	if scrapedAt.Valid {
		row.scrapedAt = scrapedAt.Time
	}

	if ings.Valid {
		row.ingredients = strings.Split(ings.String, string(ingredientSep))
	}

	if insts.Valid {
		row.instructions = strings.Split(insts.String, string(instructionSep))
	}

	return row.toDomain(), nil
}

func (r SQLReader) SearchRecipe(ctx context.Context, queryString string) ([]domain.Recipe, error) {
	rows, err := r.db.QueryContext(ctx, searchRecipeQuery, sql.Named("query", strings.ToLower(queryString)))
	if err != nil {
		return nil, fmt.Errorf("search recipes: %w", err)
	}
	defer rows.Close()

	var result []domain.Recipe

	for rows.Next() {
		var id int64
		var name string
		var sourceURL sql.NullString
		var scrapedAt sql.NullTime
		var ings, insts sql.NullString

		if err := rows.Scan(&id, &name, &sourceURL, &scrapedAt, &ings, &insts); err != nil {
			return nil, fmt.Errorf("scan recipe: %w", err)
		}

		row := dbRecipe{name: name}
		if sourceURL.Valid {
			row.sourceURL = sourceURL.String
		}

		if scrapedAt.Valid {
			row.scrapedAt = scrapedAt.Time
		}

		if ings.Valid {
			row.ingredients = strings.Split(ings.String, string(ingredientSep))
		}

		if insts.Valid {
			row.instructions = strings.Split(insts.String, string(instructionSep))
		}

		rec := row.toDomain()
		rec.ID = fmt.Sprintf("%d", id)
		result = append(result, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recipes: %w", err)
	}

	return result, nil
}

// AllRecipesForSeed returns all recipes with their ID, Name, and Ingredients populated for trie seeding.
func (r SQLReader) AllRecipesForSeed(ctx context.Context) ([]domain.Recipe, error) {
	rows, err := r.db.QueryContext(ctx, allRecipesForSeedQuery)
	if err != nil {
		return nil, fmt.Errorf("all recipes for seed: %w", err)
	}
	defer rows.Close()

	result := []domain.Recipe{}

	for rows.Next() {
		var id int64
		var name, ingredients string

		if err := rows.Scan(&id, &name, &ingredients); err != nil {
			return nil, fmt.Errorf("scan recipe: %w", err)
		}

		rec := domain.Recipe{
			ID:   strconv.FormatInt(id, 10),
			Name: name,
		}
		if ingredients != "" {
			for _, ing := range strings.Split(ingredients, string(ingredientSep)) {
				rec.Ingredients = append(rec.Ingredients, domain.Ingredient{Name: ing})
			}
		}

		result = append(result, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recipes: %w", err)
	}

	return result, nil
}

// GetJob returns the job with the given ID, or domain.ErrJobNotFound if no such job exists.
func (r SQLReader) GetJob(ctx context.Context, id string) (domain.Job, error) {
	var job domain.Job
	var idInt int64
	var statusStr string
	var startedAt, completedAt sql.NullTime
	var errorMsg sql.NullString

	err := r.db.QueryRowContext(ctx, getJobQuery, sql.Named("id", id)).
		Scan(&idInt, &job.URL, &job.RootHost, &statusStr,
			&job.CreatedAt, &startedAt, &completedAt, &errorMsg)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, fmt.Errorf("get job: %w", err)
	}

	job.ID = fmt.Sprintf("%d", idInt)

	job.Status, err = domain.ParseJobStatus(statusStr)
	if err != nil {
		return domain.Job{}, fmt.Errorf("get job: %w", err)
	}

	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}
	if errorMsg.Valid {
		job.ErrorMsg = &errorMsg.String
	}

	return job, nil
}

func (d dbRecipe) toDomain() domain.Recipe {
	r := domain.Recipe{
		Name:      d.name,
		SourceURL: d.sourceURL,
		ScrapedAt: d.scrapedAt,
	}

	for _, ing := range d.ingredients {
		r.Ingredients = append(r.Ingredients, domain.Ingredient{Name: ing})
	}

	for _, inst := range d.instructions {
		r.Instructions = append(r.Instructions, domain.Instruction{Step: inst})
	}

	return r
}
