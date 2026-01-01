package main
import (
	"fmt"
	"github.com/ibrahaknazarov/ecom/internal/configs"
	"github.com/ibrahaknazarov/ecom/internal/controller"
	"github.com/ibrahaknazarov/ecom/internal/repository"
	"github.com/ibrahaknazarov/ecom/internal/service"
	"github.com/jmoiron/sqlx"
	"_github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"log"
	"os"
)
// @title eCom API
// @contact.name eCom API Service
// @contact.url http://test.com
// @contact.email test@test.com
func main() {
	// Шаг 0. Чтение конфигураций приложения
	if err := configs.ReadSettings(); err != nil {
		log.Fatal(err)
	}

	// Шаг 1.1 Подключение бд
	dsn := fmt.Sprintf(`host=%s 
							port=%s 
							user=%s 
							password=%s  
							dbname=%s 
							sslmode=disable`,
		configs.AppSettings.PostgresParams.Host,
		configs.AppSettings.PostgresParams.Port,
		configs.AppSettings.PostgresParams.User,
		os.Getenv("POSTGRES_PASSWORD"),
		configs.AppSettings.PostgresParams.Database,
	)
	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	// Шаг 1.2 Подключение к Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", configs.AppSettings.RedisParams.Host, configs.AppSettings.RedisParams.Port),
		DB:   configs.AppSettings.RedisParams.Database,
	})

	cache := repository.NewCache(rdb)

	// Шаг 2. Инициализируем слои приложения
	repo := repository.NewRepository(db)
	svc := service.NewService(repo, cache)
	ctrl := controller.NewController(svc)

	// Шаг 3. Запускаем http-server
	if err = ctrl.RunServer(fmt.Sprintf(":%s", configs.AppSettings.AppParams.PortRun)); err != nil {
		log.Fatal(err)
	}

	// Шаг 4. Закрываем соединение с бд
	if err = db.Close(); err != nil {
		log.Fatal(err)
	}
}
