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

### Menjalankan Telegram Bot
Buat bot melalui [@BotFather](https://t.me/BotFather), lalu atur token bot sebagai environment variable. Jangan masukkan token ke source code atau commit ke repository.

PowerShell:
```powershell
$env:TELEGRAM_BOT_TOKEN = "token-dari-BotFather"
go run ./cmd/telegram
```

Bot berjalan menggunakan long polling dan menyediakan perintah `/start`, `/help`, serta `/ping`.
