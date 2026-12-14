### Menginstall Golang Migrate
```shell
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Menjalankan Migrate UP
Jalankan dari root repository dan sesuaikan connection string PostgreSQL:
```shell
migrate -path db/migrations -database "postgres://user:password@localhost:5432/namadb?sslmode=disable" up
```

### Migrate Down
```shell
migrate -path db/migrations -database "postgres://user:password@localhost:5432/namadb?sslmode=disable" down -all
```

### Menjalankan Unit test
```shell
go test -v ./internal/modules/user/...
```

### Menguji koneksi Telegram
Buat bot melalui [@BotFather](https://t.me/BotFather), lalu atur token di `config.json` pada `telegram.bot_token` atau melalui environment variable. Jangan commit token asli ke repository.

PowerShell:
```powershell
$env:TELEGRAM_BOT_TOKEN = "token-dari-BotFather"
go run ./cmd/telegram
```

Program memverifikasi koneksi bot, lalu melakukan long polling dan merespons perintah `/help`.
