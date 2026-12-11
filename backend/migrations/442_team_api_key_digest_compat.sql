-- Keep personal credentials digest-only and permit the domain-separated team
-- digest only on team-owned keys. Do not rewrite historical credentials/data.
SET LOCAL lock_timeout = '5s';

ALTER TABLE api_keys DROP CONSTRAINT api_keys_digest_only;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_digest_only CHECK (
    key ~ '^\$sha256\$[0-9a-f]{64}\$'
    OR (team_id IS NOT NULL AND key ~ '^tkh_[0-9a-f]{64}$')
    OR (deleted_at IS NOT NULL AND key LIKE '__deleted__%')
);
