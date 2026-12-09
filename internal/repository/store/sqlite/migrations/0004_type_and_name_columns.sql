-- 정해진 값을 담는 열은 _type 으로, 이름 열은 대상 이름을 붙인다.
ALTER TABLE site RENAME COLUMN name TO site_name;
ALTER TABLE site RENAME COLUMN status TO status_type;
ALTER TABLE site_group RENAME COLUMN name TO group_name;
ALTER TABLE site_group RENAME COLUMN status TO status_type;
ALTER TABLE link RENAME COLUMN status TO status_type;
ALTER TABLE link_history RENAME COLUMN action TO action_type;
ALTER TABLE api_key RENAME COLUMN name TO key_name;
ALTER TABLE api_key RENAME COLUMN permission TO permission_type;
