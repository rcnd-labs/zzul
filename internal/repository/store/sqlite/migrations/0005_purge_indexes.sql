-- 사용이 끝난 링크의 정리 대상을 전체 훑기 없이 찾는다. (정리하지 않은 링크만 담는다)
CREATE INDEX link_purge_expires_idx ON link (expires_at) WHERE purged_at IS NULL AND expires_at IS NOT NULL;
CREATE INDEX link_purge_disabled_idx ON link (disabled_at) WHERE purged_at IS NULL AND disabled_at IS NOT NULL;
