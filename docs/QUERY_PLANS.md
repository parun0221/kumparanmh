docker compose up -d --build        # jalankan semua (migrate otomatis)
docker compose logs -f api          # lihat log api
docker compose up -d --build api    # rebuild api saja
docker compose --profile ui up -d   # tambah OpenSearch Dashboards
docker compose run --rm api go test ./...   # jalankan test
docker compose down                 # stop, data tetap
docker compose down -v              # stop + hapus data

docker compose exec postgres psql -U article -d article -c "\d authors"