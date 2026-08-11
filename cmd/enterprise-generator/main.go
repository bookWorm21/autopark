package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	"autopark/internal/config"
	driver_queries "autopark/internal/gen/queries/driver"
	enterprise_queries "autopark/internal/gen/queries/enterprise"
	vehicle_queries "autopark/internal/gen/queries/vehicle"
	"autopark/internal/pkg/postgres"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	manufactureYearMin = 2015
	manufactureYearMax = 2024

	mileageMax = 200_000

	priceAmountMin = 500_000
	priceAmountMax = 8_000_000

	salaryMin = 50_000
	salaryMax = 200_000

	driverYearOfBirthMin = 1965
	driverYearOfBirthMax = 2004

	driverEveryNth = 10

	priceCurrency  = "RUB"
	salaryCurrency = "RUB"
)

var (
	enterpriseNames = []string{
		"Автоальянс", "ТрансЭкспресс", "ГрузоТранс", "ЛогистикПлюс",
		"АвтоИмперия", "Дороги России", "Скорость", "Магистраль",
		"ТрансАвто", "АвтоЛидер",
	}
	enterpriseEmails = []string{
		"info@autoalliance.ru", "contact@transexpress.ru", "office@gruzotrans.ru",
		"support@logistikplus.ru", "info@autoimperia.ru", "hello@dorogi-rossii.ru",
		"mail@skorost.ru", "admin@magistral.ru", "info@transauto.ru", "lead@autolider.ru",
	}
	enterpriseWebsites = []string{
		"autoalliance.ru", "transexpress.ru", "gruzotrans.ru",
		"logistikplus.ru", "autoimperia.ru", "dorogi-rossii.ru",
		"skorost.ru", "magistral.ru", "transauto.ru", "autolider.ru",
	}
	surnames = []string{
		"Иванов", "Петров", "Сидоров", "Кузнецов", "Смирнов",
		"Попов", "Васильев", "Зайцев", "Морозов", "Волков",
		"Козлов", "Новиков", "Титов", "Федоров", "Павлов",
	}
	firstNames = []string{
		"Иван", "Петр", "Алексей", "Дмитрий", "Сергей",
		"Андрей", "Максим", "Артем", "Михаил", "Владимир",
		"Александр", "Николай", "Евгений", "Олег", "Роман",
	}
	countries = []string{
		"Япония", "Германия", "Россия", "Китай", "Корея",
		"США", "Франция", "Италия", "Чехия", "Швеция",
	}
	models = []int64{1, 2, 3}
)

type vehicleNumberPool struct {
	used map[string]struct{}
	rng  *rand.Rand
}

func newVehicleNumberPool() *vehicleNumberPool {
	return &vehicleNumberPool{
		used: make(map[string]struct{}),
		rng:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (p *vehicleNumberPool) next() string {
	letters := []rune("АВЕКМНОРСТУХ")
	for {
		buf := make([]rune, 9)
		buf[0] = letters[p.rng.Intn(len(letters))]
		buf[1] = letters[p.rng.Intn(len(letters))]
		buf[2] = letters[p.rng.Intn(len(letters))]
		buf[3] = rune('0' + p.rng.Intn(10))
		buf[4] = rune('0' + p.rng.Intn(10))
		buf[5] = rune('0' + p.rng.Intn(10))
		buf[6] = letters[p.rng.Intn(len(letters))]
		buf[7] = letters[p.rng.Intn(len(letters))]
		buf[8] = rune('0' + p.rng.Intn(10))

		plate := string(buf)
		if _, exists := p.used[plate]; !exists {
			p.used[plate] = struct{}{}
			return plate
		}
	}
}

func main() {
	ctx := context.Background()

	vehicleCount := flag.Int("vehicles", 100, "количество создаваемых машин")
	enterpriseID := flag.Int64("enterprise-id", 0, "ID существующего предприятия (если не указан, создаётся новое)")
	managerIDValue := flag.Int64("manager-id", 1, "ID менеджера")
	configPath := flag.String("config", config.DefaultConfigPath, "путь к файлу конфигурации")
	flag.Parse()

	if *vehicleCount <= 0 {
		fmt.Fprintln(os.Stderr, "vehicle count must be > 0")
		os.Exit(1)
	}

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	pgPool, err := postgres.NewPool(ctx, cfg.DB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect to database: %v\n", err)
		os.Exit(1)
	}
	defer pgPool.Close()

	vehicleQ := vehicle_queries.New(pgPool)
	driverQ := driver_queries.New(pgPool)
	enterpriseQ := enterprise_queries.New(pgPool)

	managerID := pgtype.Int8{Int64: *managerIDValue, Valid: true}

	var entID int64

	if *enterpriseID > 0 {
		// Используем существующее предприятие
		entID = *enterpriseID
		fmt.Printf("Используется существующее предприятие (ID=%d)\n", entID)
	} else {
		// Создаём новое предприятие
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		idx := rng.Intn(len(enterpriseNames))

		enterpriseIDResult, err := enterpriseQ.CreateEnterprise(ctx, enterprise_queries.CreateEnterpriseParams{
			RequestedManagerID: managerID,
			EnterpriseName:     enterpriseNames[idx],
			EnterpriseEmail:    enterpriseEmails[idx],
			EnterpriseWebsite:  enterpriseWebsites[idx],
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "create enterprise: %v\n", err)
			os.Exit(1)
		}

		entID = enterpriseIDResult.Int64
		fmt.Printf("Создано предприятие «%s» (ID=%d)\n", enterpriseNames[idx], entID)
	}

	pool := newVehicleNumberPool()

	for i := 0; i < *vehicleCount; i++ {
		modelID := models[rand.Intn(len(models))]
		manufactureYear := int16(manufactureYearMin + rand.Intn(manufactureYearMax-manufactureYearMin+1))
		mileage := int32(rand.Intn(mileageMax))
		priceAmount := int64(priceAmountMin + rand.Intn(priceAmountMax-priceAmountMin+1))

		var vehicleID int64
		vehicleID, err = vehicleQ.CreateVehicle(ctx, vehicle_queries.CreateVehicleParams{
			VehicleNumber:      pool.next(),
			CountryOfOrigin:    countries[rand.Intn(len(countries))],
			Mileage:            mileage,
			ManufactureYear:    manufactureYear,
			PriceAmount:        priceAmount,
			PriceCurrency:      priceCurrency,
			ModelID:            pgtype.Int8{Int64: modelID, Valid: true},
			EnterpriseID:       pgtype.Int8{Int64: entID, Valid: true},
			RequestedManagerID: managerID,
		})
		if err != nil {
			fmt.Printf("create vehicle #%d: %v (пропускаем)\n", i+1, err)
			continue
		}
		fmt.Printf("  [+] Машина #%d (ID=%d) создана\n", i+1, vehicleID)

		if i%driverEveryNth == driverEveryNth-1 {
			yearOfBirth := int16(driverYearOfBirthMin + rand.Intn(driverYearOfBirthMax-driverYearOfBirthMin+1))
			salary := int64(salaryMin + rand.Intn(salaryMax-salaryMin+1))

			var driverID int64
			driverID, err = driverQ.CreateDriver(ctx, driver_queries.CreateDriverParams{
				Surname:        surnames[rand.Intn(len(surnames))],
				FirstName:      firstNames[rand.Intn(len(firstNames))],
				YearOfBirth:    yearOfBirth,
				Salary:         salary,
				SalaryCurrency: salaryCurrency,
				EnterpriseID:   pgtype.Int8{Int64: entID, Valid: true},
			})
			if err != nil {
				fmt.Printf("create driver for vehicle #%d: %v (пропускаем)\n", i+1, err)
				continue
			}

			if err = vehicleQ.LinkDriverToVehicle(ctx, vehicle_queries.LinkDriverToVehicleParams{
				DriverID:  pgtype.Int8{Int64: driverID, Valid: true},
				VehicleID: pgtype.Int8{Int64: vehicleID, Valid: true},
			}); err != nil {
				fmt.Printf("link driver #%d to vehicle #%d: %v\n", driverID, vehicleID, err)
				continue
			}
			fmt.Printf("      Водитель #%d назначен на машину #%d\n", driverID, vehicleID)
		}
	}

	fmt.Println("\nГенерация завершена!")
}
