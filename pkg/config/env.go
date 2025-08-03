package config

import (
	"log"
	"os"
	"path/filepath"
	"regexp"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	// Regex que encontra até "my-home-construction-poc-backend"
	projectRootRegex := regexp.MustCompile(`^(.*my-home-construction-poc-backend)`)

	currentDir, err := os.Getwd()
	if err != nil {
		log.Printf("❌ Erro ao obter diretório atual: %v", err)
		return
	}

	match := projectRootRegex.FindStringSubmatch(currentDir)
	if len(match) < 2 {
		log.Println("⚠️ Não foi possível determinar o caminho base do projeto para carregar o .env")
		return
	}
	rootPath := match[1]
	envPath := filepath.Join(rootPath, ".env")

	if err := godotenv.Load(envPath); err != nil {
		log.Println("⚠️ Arquivo .env não encontrado, usando variáveis de ambiente do sistema")
	} else {
		log.Printf("✅ Variáveis de ambiente carregadas de %s", envPath)
	}
}

func GetEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
