// Package seed inserts demonstration data into an empty database.
// It is called on startup when SEED_ON_START=true and the reports table is empty.
//
// The seed data demonstrates:
//  1. Strong match    — black backpack (lost) vs dark backpack (found) at same location
//  2. Strong match    — blue water bottle (lost) vs water bottle (found) at same location
//  3. Possible match  — red wallet (lost) vs red wallet (found) at nearby location, next day
//  4. Weak/no match   — student ID card (found, different location, week later)
//  5. Unrelated       — black umbrella found at a completely different place/time
//  6. Missing fields  — lost keys with no color/description
package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/anewgd/lostfound/internal/database/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Run inserts seed data if the reports table is empty.
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	queries := sqlc.New(pool)
	count, err := queries.CountReports(ctx)
	if err != nil {
		return fmt.Errorf("count reports: %w", err)
	}
	if count > 0 {
		return nil // Already seeded.
	}

	now := time.Now()

	// Scenario 1: Strong match — backpack lost and found at library, 4 hours apart.
	lostBackpackTime := now.Add(-3 * 24 * time.Hour).Add(-6 * time.Hour)
	foundBackpackTime := lostBackpackTime.Add(4 * time.Hour)

	// Scenario 2: Strong match — water bottle.
	lostBottleTime := now.Add(-2 * 24 * time.Hour).Add(-5 * time.Hour)
	foundBottleTime := lostBottleTime.Add(3 * time.Hour)

	// Scenario 3: Possible match — wallet, next day, nearby location.
	lostWalletTime := now.Add(-5 * 24 * time.Hour).Add(-2 * time.Hour)
	foundWalletTime := lostWalletTime.Add(20 * time.Hour)

	// Scenario 4: Weak/no match — student ID card lost but found at different place a week later.
	lostCardTime := now.Add(-8 * 24 * time.Hour)
	foundCardTime := now.Add(-1 * 24 * time.Hour)

	// Scenario 5: Unrelated — umbrella found at a completely different time and place.
	foundUmbrellaTime := now.Add(-1 * 24 * time.Hour).Add(-2 * time.Hour)

	// Scenario 6: Missing fields — lost keys, no color or description.
	lostKeysTime := now.Add(-4 * 24 * time.Hour)

	const q = `
		INSERT INTO reports (type, title, description, category, color, location, occurred_at)
		VALUES
		-- Scenario 1a: Lost backpack
		('lost',  'Black backpack',         'Black backpack containing a laptop charger and notebook', 'backpack', 'black', 'library',          $1),
		-- Scenario 1b: Found backpack (strong match)
		('found', 'Dark backpack',           'Dark-colored backpack found near the library entrance, may contain laptop charger', 'backpack', 'dark', 'library entrance', $2),
		-- Scenario 2a: Lost water bottle
		('lost',  'Blue water bottle',       'Blue metal water bottle with stickers on the side', 'other', 'blue', 'gym',              $3),
		-- Scenario 2b: Found water bottle (strong match)
		('found', 'Water bottle',            'Found blue bottle near gym entrance, has stickers', 'other', 'blue', 'gym',              $4),
		-- Scenario 3a: Lost wallet
		('lost',  'Red leather wallet',      'Red leather wallet with student ID and some cash', 'wallet', 'red',  'cafeteria',        $5),
		-- Scenario 3b: Found wallet (possible match — different location, next day)
		('found', 'Red wallet',              'Found a red wallet near the coffee shop, contains cards', 'wallet', 'red', 'coffee shop', $6),
		-- Scenario 4a: Lost student ID card
		('lost',  'Student ID card',         NULL, 'cards',  NULL,    'cafeteria',        $7),
		-- Scenario 4b: Found ID card at different place, week later (weak/no match)
		('found', 'Student ID card',         'Found a student ID card on the floor', 'cards', NULL, 'admin building', $8),
		-- Scenario 5: Unrelated — umbrella found at lecture hall (should not match anything)
		('found', 'Black umbrella',          'Black umbrella left in lecture hall row C', 'other', 'black', 'lecture hall', $9),
		-- Scenario 6: Lost keys with no optional fields
		('lost',  'Keys',                    NULL, 'keys',   NULL,    'dorms',            $10)
	`

	_, err = pool.Exec(ctx, q,
		lostBackpackTime,
		foundBackpackTime,
		lostBottleTime,
		foundBottleTime,
		lostWalletTime,
		foundWalletTime,
		lostCardTime,
		foundCardTime,
		foundUmbrellaTime,
		lostKeysTime,
	)
	if err != nil {
		return fmt.Errorf("insert seed data: %w", err)
	}

	return nil
}
