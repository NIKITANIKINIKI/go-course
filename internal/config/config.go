package config
import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	Port string
}

func Load(portOverride string) (*Config, error){
	_ = godotenv.Load()

	port:= os.Getenv("PORT")
	if port==""{
		port = "8080"
	}

	if portOverride!=""{
		port = portOverride
	}

	return &Config{
		Port:port,
	}, nil

}