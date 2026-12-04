# Query Plans

## Setup
- **Machine:** Docker container (PostgreSQL 16)
- **Data Volume:** 1,000,000 rows

## 1. Unfiltered Article List
```sql
EXPLAIN (ANALYZE, BUFFERS) 
SELECT id, author_id, title, body, created_at, updated_at 
FROM articles 
ORDER BY created_at DESC, id DESC 
LIMIT 10;
```
**Plan:**
```text
 Limit  (cost=0.42..1.16 rows=10 width=78) (actual time=0.333..0.336 rows=10 loops=1)
   Buffers: shared hit=4
   ->  Index Scan using articles_created_idx on articles  (cost=0.42..73440.99 rows=1000000 width=78) (actual time=0.332..0.334 rows=10 loops=1)
         Buffers: shared hit=4
 Planning:
   Buffers: shared hit=154 read=1
 Planning Time: 2.119 ms
 Execution Time: 0.385 ms
```

## 2. Author Filter (Large Author)
```sql
EXPLAIN (ANALYZE, BUFFERS) 
SELECT id, author_id, title, body, created_at, updated_at 
FROM articles 
WHERE author_id = 1 
ORDER BY created_at DESC, id DESC 
LIMIT 10;
```
**Plan:**
```text
 Limit  (cost=0.42..2.30 rows=10 width=78) (actual time=0.588..0.592 rows=10 loops=1)
   Buffers: shared hit=4 read=3
   ->  Index Scan using articles_author_created_idx on articles  (cost=0.42..55931.08 rows=298633 width=78) (actual time=0.587..0.589 rows=10 loops=1)
         Index Cond: (author_id = 1)
         Buffers: shared hit=4 read=3
 Planning:
   Buffers: shared hit=162
 Planning Time: 2.131 ms
 Execution Time: 0.656 ms
```

## 3. Author Filter (Long-tail Author)
```sql
EXPLAIN (ANALYZE, BUFFERS) 
SELECT id, author_id, title, body, created_at, updated_at 
FROM articles 
WHERE author_id = 10000 
ORDER BY created_at DESC, id DESC 
LIMIT 10;
```
**Plan:**
```text
 Limit  (cost=0.42..31.48 rows=10 width=78) (actual time=0.484..0.649 rows=10 loops=1)
   Buffers: shared hit=16
   ->  Index Scan using articles_author_created_idx on articles  (cost=0.42..227.14 rows=73 width=78) (actual time=0.483..0.645 rows=10 loops=1)
         Index Cond: (author_id = 10000)
         Buffers: shared hit=16
 Planning:
   Buffers: shared hit=162
 Planning Time: 1.761 ms
 Execution Time: 0.703 ms
```

## 4. Keyword Query
```sql
EXPLAIN (ANALYZE, BUFFERS) 
SELECT id, author_id, title, body, created_at, updated_at 
FROM articles 
WHERE title ILIKE '%Title 100%' OR body ILIKE '%Title 100%' 
ORDER BY created_at DESC, id DESC 
LIMIT 10;
```
**Plan:**
```text
 Limit  (cost=4409.20..4409.23 rows=10 width=78) (actual time=75.926..75.932 rows=10 loops=1)
   Buffers: shared hit=1099 read=44
   ->  Sort  (cost=4409.20..4409.45 rows=100 width=78) (actual time=75.921..75.924 rows=10 loops=1)
         Sort Key: created_at DESC, id DESC
         Sort Method: top-N heapsort  Memory: 27kB
         Buffers: shared hit=1099 read=44
         ->  Bitmap Heap Scan on articles  (cost=4031.52..4407.04 rows=100 width=78) (actual time=71.702..75.009 rows=1111 loops=1)
               Recheck Cond: ((title ~~* '%Title 100%'::text) OR (body ~~* '%Title 100%'::text))
               Rows Removed by Index Recheck: 20
               Heap Blocks: exact=27
               Buffers: shared hit=1093 read=44
               ->  BitmapOr  (cost=4031.52..4031.52 rows=100 width=0) (actual time=71.432..71.433 rows=0 loops=1)
                     Buffers: shared hit=1093 read=17
                     ->  Bitmap Index Scan on articles_title_trgm  (cost=0.00..160.28 rows=100 width=0) (actual time=71.376..71.376 rows=1131 loops=1)
                           Index Cond: (title ~~* '%Title 100%'::text)
                           Buffers: shared hit=1085 read=17
                     ->  Bitmap Index Scan on articles_body_trgm  (cost=0.00..3871.19 rows=1 width=0) (actual time=0.020..0.020 rows=0 loops=1)
                           Index Cond: (body ~~* '%Title 100%'::text)
                           Buffers: shared hit=8
 Planning:
   Buffers: shared hit=168 dirtied=2
 Planning Time: 6.544 ms
 Execution Time: 76.492 ms
```
