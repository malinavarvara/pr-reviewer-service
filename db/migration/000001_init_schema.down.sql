SET session_replication_role = 'replica';

DROP TABLE IF EXISTS pull_request_reviewers CASCADE;
DROP TABLE IF EXISTS pull_requests CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS teams CASCADE;

SET session_replication_role = 'origin';