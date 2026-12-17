CREATE TABLE IF NOT EXISTS conversions (
  id             BIGSERIAL PRIMARY KEY,
  kind           TEXT NOT NULL CHECK (kind IN ('aniversario','ativacao','avulso')),
  file_name      TEXT NOT NULL UNIQUE,
  source_name    TEXT NOT NULL,
  reference_date DATE NOT NULL,
  extra_field    TEXT NOT NULL,
  row_count      INT  NOT NULL,
  skipped        JSONB NOT NULL DEFAULT '[]',
  csv_content    TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS conversions_created_idx ON conversions (created_at DESC);
