CREATE TABLE articles (
  id         BIGSERIAL   PRIMARY KEY,
  author_id  BIGINT      NOT NULL REFERENCES authors (id),
  title      text        NOT NULL CHECK (btrim(title) <> ''),
  body       text        NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);


-- daftar tanpa filter dan keyset pagination: ORDER BY created_at DESC, id DESC
CREATE INDEX articles_created_idx ON articles (created_at DESC, id DESC);

-- filter penulis, urut terbaru: berlaku untuk penulis besar maupun ekor panjang
CREATE INDEX articles_author_created_idx ON articles (author_id, created_at DESC, id DESC);
