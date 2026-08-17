CREATE TABLE IF NOT EXISTS rule_sets(id text PRIMARY KEY,name text NOT NULL,version integer NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS rules(id text NOT NULL,set_id text NOT NULL REFERENCES rule_sets(id),version integer NOT NULL,strategy text NOT NULL,pattern text NOT NULL,severity integer NOT NULL,state text NOT NULL,PRIMARY KEY(id,version));
CREATE TABLE IF NOT EXISTS scan_jobs(id text PRIMARY KEY,state text NOT NULL,started_at timestamptz,finished_at timestamptz,error text NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS findings(id bigserial PRIMARY KEY,job_id text NOT NULL REFERENCES scan_jobs(id),rule_id text NOT NULL,file_path text NOT NULL,line integer NOT NULL,evidence text NOT NULL,status text NOT NULL);
