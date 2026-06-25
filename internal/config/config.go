package config

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	ServerPort string
}

func Load() *Config {
	return &Config{
		DBHost:     "db",
		DBPort:     "3306",
		DBUser:     "root",
		DBPassword: "rootpassword",
		DBName:     "grooming_salon",
		JWTSecret:  "super-secret-key-change-in-production",
		ServerPort: "8080",
	}
}

func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?charset=utf8mb4&parseTime=true&loc=Local"
}
