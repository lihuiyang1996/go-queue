package application

import (
	"github.com/spf13/viper"
	"log"
)

type Env struct {
	AppEnv         string `mapstructure:"APP_ENV"`
	ServerAddress  string `mapstructure:"SERVER_ADDRESS"`
	ContextTimeout int    `mapstructure:"CONTEXT_TIMEOUT"`
	CronTime       int    `mapstructure:"CRON_TIME"`
	DbUsername     string `mapstructure:"DB_USERNAME"`
	DbPassword     string `mapstructure:"DB_PASSWORD"`
	DbHost         string `mapstructure:"DB_HOST"`
	DbName         string `mapstructure:"DB_NAME"`
	SqsQueueURL    string `mapstructure:"SQS_QUEUE_URL"`
	SqsRegion      string `mapstructure:"SQS_Region"`
	SqsEndpoint    string `mapstructure:"SQS_Endpoint"`
}

// LoadEnv loads .env file if present
func LoadEnv() *Env {
	env := Env{}
	viper.SetConfigFile(".env")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("Can't find the file .env : ", err)
	}

	err = viper.Unmarshal(&env)
	if err != nil {
		log.Fatal("Environment can't be loaded: ", err)
	}

	if env.AppEnv == "development" {
		log.Println("The App is running in development env")
	}

	return &env
}
