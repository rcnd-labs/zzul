-- 사이트로 좁힌 목록을 최신 순으로 정렬 없이 읽는다.
CREATE INDEX link_site_idx ON link (site_id, link_id);
