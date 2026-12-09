-- 사용이 끝난 링크의 정리 : 중지한 시각과 정리한 시각.
ALTER TABLE link ADD COLUMN disabled_at INTEGER;
ALTER TABLE link ADD COLUMN purged_at INTEGER;
-- 이미 중지한 링크는 마지막 변경 시각을 중지한 시각으로 본다.
UPDATE link SET disabled_at = updated_at WHERE status = 'disabled';
