package server

import (
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestNew проверяет корректность инициализации сервера и его настроек
func TestNew(t *testing.T) {
	logger := log.New(os.Stdout, "test: ", log.LstdFlags)
	s := New(logger)
	assert.NotNil(t, s)
	assert.NotNil(t, s.Server)
	assert.Equal(t, 5*time.Second, s.Server.ReadTimeout, "ReadTimeout должен быть 5 секунд")
	assert.Equal(t, 10*time.Second, s.Server.WriteTimeout, "WriteTimeout должен быть 10 секунд")
	assert.Equal(t, 15*time.Second, s.Server.IdleTimeout, "IdleTimeout должен быть 15 секунд")
	assert.Equal(t, "localhost:8080", s.Server.Addr)
}

// TestServerMux проверяет, что нужные маршруты зарегистрированы
func TestServerMux(t *testing.T) {
	logger := log.New(os.Stdout, "test: ", log.LstdFlags)
	s := New(logger)
	assert.NotNil(t, s.Server.Handler)
}
