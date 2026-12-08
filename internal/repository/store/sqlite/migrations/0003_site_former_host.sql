-- 사이트가 예전에 쓴 호스트. 다른 사이트가 쓰면 배포한 단축 URL 이 다른 링크로 다시 발급될 수 있다.
CREATE TABLE site_former_host (
    host    TEXT PRIMARY KEY,
    site_id TEXT NOT NULL REFERENCES site(site_id)
);
