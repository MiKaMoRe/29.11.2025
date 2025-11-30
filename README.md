## Link checker

Для запуска:
```sh
mv .env.example .env
APP_ENV=dev go run cmd/main.go
```

Скрипты для тестов:
```sh
curl -d '{"links": ["www.google.com", "google.com"]}' localhost:8080/check
curl -d '{"links": ["discord.gg"]}' localhost:8080/check
curl -d '{"links": ["neworiginalurl.gg"]}' localhost:8080/check
curl 'localhost:8080/check?links_list=1,2' --output output.pdf
```

