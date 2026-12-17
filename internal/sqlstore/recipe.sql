-- name: GetRecipe
SELECT
    r.name,
    r.source_url,
    r.scraped_at,
    (SELECT GROUP_CONCAT(i.name, char(31))
     FROM ingredients i
     WHERE i.recipe_id = r.id) AS ingredients,
    (SELECT GROUP_CONCAT(step, char(30))
     FROM (SELECT step FROM instructions WHERE recipe_id = r.id ORDER BY step_num)) AS instructions
FROM recipes r
WHERE r.id = @id

-- name: CreateRecipe
INSERT OR IGNORE INTO recipes (name, source_url, scraped_at) VALUES (@name, @source_url, @scraped_at)

-- name: CreateIngredient
INSERT INTO ingredients (recipe_id, name) VALUES (@recipe_id, @name)

-- name: CreateInstruction
INSERT INTO instructions (recipe_id, step_num, step) VALUES (@recipe_id, @step_num, @step)

-- name: SearchRecipe
SELECT
    r.id,
    r.name,
    r.source_url,
    r.scraped_at,
    (SELECT GROUP_CONCAT(i.name, char(31))
     FROM ingredients i
     WHERE i.recipe_id = r.id) AS ingredients,
    (SELECT GROUP_CONCAT(step, char(30))
     FROM (SELECT step FROM instructions WHERE recipe_id = r.id ORDER BY step_num)) AS instructions
FROM recipe_search
JOIN recipes r ON r.id = recipe_search.rowid
WHERE recipe_search MATCH @query
ORDER BY rank


-- name: AllRecipesForSeed
SELECT
    r.id,
    r.name,
    COALESCE(GROUP_CONCAT(i.name, char(31)), '') AS ingredients
FROM recipes r
LEFT JOIN ingredients i ON i.recipe_id = r.id
GROUP BY r.id
ORDER BY r.id

-- name: SchemaExists
SELECT (
    SELECT COUNT(*) FROM sqlite_schema WHERE type='table' AND name IN ('recipes', 'scrape_jobs')
) = 2 AS schema_exists;