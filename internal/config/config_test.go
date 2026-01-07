package config

import (
	"os"
	"testing"
)

func TestLoad_DefaultPort(t *testing.T){
	os.Unsetenv("PORT")

	cfg, err := Load("")
	if err!=nil{
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port!="8080"{
		t.Fatalf("expected port 8080, got %s", cfg.Port)
	}

}