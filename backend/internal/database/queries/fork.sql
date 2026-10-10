-- name: ReleaseGitOpsManagedProjects :many
UPDATE projects SET gitops_managed_by = NULL, updated_at = @updated_at WHERE gitops_managed_by = @sync_id RETURNING *;

-- name: DetachGitOpsSync :exec
UPDATE gitops_syncs SET project_id = NULL, auto_sync = FALSE, updated_at = @updated_at WHERE id = @id;

-- name: ClearOrphanedProjectGitOpsLinks :execrows
UPDATE projects SET gitops_managed_by = NULL, updated_at = @updated_at
WHERE gitops_managed_by IS NOT NULL AND gitops_managed_by <> '' AND gitops_managed_by NOT IN (SELECT id FROM gitops_syncs);
