-- Match SavePrize for existing ordinary pools, including exhausted prizes.
-- Serialize with draws so an in-flight decrement cannot undo the conversion.
WITH ordinary AS (
    SELECT p.id
    FROM lottery_pools p
    WHERE p.deleted_at IS NULL
      AND p.mode IN ('single', 'cumulative')
      AND NOT EXISTS (SELECT 1 FROM lottery_campaigns c WHERE c.pool_id = p.id)
    ORDER BY p.id
    FOR UPDATE OF p
)
UPDATE lottery_prizes AS prize
SET stock = -1, updated_at = clock_timestamp()
FROM ordinary
WHERE prize.pool_id = ordinary.id
  AND prize.deleted_at IS NULL
  AND prize.stock >= 0;
