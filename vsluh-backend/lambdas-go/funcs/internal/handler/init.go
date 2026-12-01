package handler

import (
	"context"
	"log"
	"os"
	"time"

	"common/ai"

	"funcs/internal/mailer"
	"funcs/internal/repo"
	"funcs/internal/storage"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

// tokenTTL — срок жизни токена сессии. Продления нет: по истечении пользователь входит заново.
const tokenTTL = 30 * 24 * time.Hour

var (
	botToken    string
	users       *repo.Users
	checks      *repo.Checks
	segments    *repo.Segments
	analytics   *repo.Events
	reviews     *repo.Reviews
	tasks       *repo.Tasks
	audioStore  *storage.Audio
	models      *ai.Client
	jwtSecret   []byte
	usersTable  string
	checksTable string
	audioBucket string
	// segmentsTable и eventsTable — живая расшифровка кусков и продуктовая аналитика.
	segmentsTable string
	eventsTable   string
	// reviewsTable — публичные отзывы после разбора.
	reviewsTable string
	// tasksTable — центр заданий: упражнения, назначенные по разборам.
	tasksTable string
	// analyticsKey открывает сводку аналитики. Пусто — сводка отвечает 503.
	analyticsKey string
	// mailer шлёт письма подтверждения почты; siteURL — куда ведёт ссылка из письма.
	mails   *mailer.SES
	siteURL string
	// verifyRequired закрывает разбор аккаунтам, не подтвердившим почту за VerifyGrace.
	verifyRequired bool
)

// Init выполняется на холодном старте: читает конфигурацию и поднимает зависимости.
// Ошибка здесь роняет лямбду до начала обслуживания запросов — это осознанно.
func Init(ctx context.Context) error {
	botToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	jwtSecret = []byte(os.Getenv("AUTH_JWT_SECRET"))
	usersTable = os.Getenv("DYNAMODB_USERS_TABLE_NAME")
	checksTable = os.Getenv("DYNAMODB_CHECKS_TABLE_NAME")
	audioBucket = os.Getenv("AUDIO_BUCKET_NAME")
	segmentsTable = os.Getenv("DYNAMODB_SEGMENTS_TABLE_NAME")
	eventsTable = os.Getenv("DYNAMODB_EVENTS_TABLE_NAME")
	reviewsTable = os.Getenv("DYNAMODB_REVIEWS_TABLE_NAME")
	tasksTable = os.Getenv("DYNAMODB_TASKS_TABLE_NAME")
	analyticsKey = os.Getenv("ANALYTICS_KEY")
	siteURL = os.Getenv("SITE_URL")
	verifyRequired = os.Getenv("EMAIL_VERIFY_REQUIRED") == "true"

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return err
	}
	db := dynamodb.NewFromConfig(cfg)
	users = repo.NewUsers(db, usersTable)
	checks = repo.NewChecks(db, checksTable)
	segments = repo.NewSegments(db, segmentsTable)
	analytics = repo.NewEvents(db, eventsTable)
	reviews = repo.NewReviews(db, reviewsTable)
	tasks = repo.NewTasks(db, tasksTable)
	audioStore = storage.NewAudio(s3.NewFromConfig(cfg), audioBucket)
	// Кривой адрес отправителя выключает только письма, а не всю лямбду.
	if mails, err = mailer.New(sesv2.NewFromConfig(cfg), os.Getenv("EMAIL_FROM")); err != nil {
		log.Printf("письма отключены: %v", err)
	}

	models = ai.New(ai.Config{
		APIKey:   os.Getenv("DASHSCOPE_API_KEY"),
		BaseURL:  os.Getenv("DASHSCOPE_BASE_URL"),
		ASRModel: os.Getenv("DASHSCOPE_ASR_MODEL"),
		LLMModel: os.Getenv("DASHSCOPE_LLM_MODEL"),
	})

	// Без секрета подписывать токены нечем. Роняем не всю лямбду, а только вход:
	// health и список тем должны работать и на недонастроенном окружении.
	if !authReady() {
		log.Print("auth отключён: нужны AUTH_JWT_SECRET и DYNAMODB_USERS_TABLE_NAME")
	}
	if !checksReady() {
		log.Print("разбор отключён: нужны DYNAMODB_CHECKS_TABLE_NAME, AUDIO_BUCKET_NAME и ключ Model Studio")
	}
	if segmentsTable == "" {
		log.Print("живая расшифровка отключена: нужен DYNAMODB_SEGMENTS_TABLE_NAME")
	}
	if eventsTable == "" {
		log.Print("аналитика отключена: нужен DYNAMODB_EVENTS_TABLE_NAME")
	}
	if reviewsTable == "" {
		log.Print("отзывы отключены: нужен DYNAMODB_REVIEWS_TABLE_NAME")
	}
	if tasksTable == "" {
		log.Print("задания отключены: нужен DYNAMODB_TASKS_TABLE_NAME")
	}
	if !mailReady() {
		log.Print("подтверждение почты отключено: нужны EMAIL_FROM и SITE_URL")
	}
	if !models.LLMReady() {
		log.Print("совет текстовой модели отключён: не задан DASHSCOPE_LLM_MODEL")
	}
	return nil
}

// authReady сообщает, может ли лямбда обслуживать вход и регистрацию.
func authReady() bool {
	return len(jwtSecret) > 0 && usersTable != ""
}

// checksReady сообщает, можно ли принимать записи на разбор. Текстовая модель
// в этот список не входит: совет необязателен, метрики считаются и без него.
func checksReady() bool {
	return checksTable != "" && audioStore.Ready() && models.ASRReady()
}

// segmentsReady сообщает, можно ли принимать куски записи на живую расшифровку.
func segmentsReady() bool {
	return segmentsTable != "" && models.ASRReady()
}

// eventsReady сообщает, есть ли куда писать аналитику.
func eventsReady() bool {
	return eventsTable != ""
}

// reviewsReady сообщает, можно ли принимать и показывать отзывы. Отзыв
// привязан к разбору, поэтому без таблицы проверок он тоже не работает.
func reviewsReady() bool {
	return reviewsTable != "" && checksTable != ""
}

// tasksReady сообщает, работает ли центр заданий. Задания назначаются
// по разборам, поэтому без таблицы проверок они тоже не работают.
func tasksReady() bool {
	return tasksTable != "" && checksTable != ""
}
