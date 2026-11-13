package config

type Service struct {
	Name string `env:"APP_NAME,required,notEmpty"`
	Port string `env:"APP_PORT,required,notEmpty"`
}

type Postgres struct {
	Host     string `env:"POSTGRES_HOST,required,notEmpty"`
	Port     string `env:"POSTGRES_PORT" envDefault:"5432"`
	User     string `env:"POSTGRES_USER,required,notEmpty"`
	Password string `env:"POSTGRES_PASSWORD,required,notEmpty"`
	DBName   string `env:"POSTGRES_DB,required,notEmpty"`
	SSLMode  string `env:"POSTGRES_SSLMODE" envDefault:"disable"`
}

type Redis struct {
	Addr     string `env:"REDIS_ADDR,required,notEmpty"`
	User     string `env:"REDIS_USER"`
	Password string `env:"REDIS_PASSWORD"`
}