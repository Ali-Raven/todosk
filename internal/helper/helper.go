package helper

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/todosk/internal/structure"
)

func CurrentDir() string {
	current, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	return current
}

func IDGenerator() string {
	length := 6
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}

	return base64.RawURLEncoding.EncodeToString(b)[:length]
}

func LoadingExistingTasks() (structure.Tasks, error) {
	var tasks structure.Tasks

	data, err := os.ReadFile(CurrentDir() + "/data/data.json")
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return structure.Tasks{}, fmt.Errorf("file not exist : %w", err)
		}
	} else if len(data) > 0 {
		if !errors.Is(err, os.ErrNotExist) {
			if err = json.Unmarshal(data, &tasks); err != nil {
				return structure.Tasks{}, fmt.Errorf("failed to unmarshal json.", err)
			}
		}
	}

	return tasks, nil
}
