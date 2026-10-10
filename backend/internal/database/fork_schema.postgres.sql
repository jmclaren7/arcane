-- Fork-only schema (see fork_schema.go). sqlc reads it after the migrations, so the generated queries know the column.
ALTER TABLE gitops_syncs ADD COLUMN IF NOT EXISTS inject_commit_env BOOLEAN NOT NULL DEFAULT false;
