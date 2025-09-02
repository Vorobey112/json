package encoding

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
	"gopkg.in/yaml.v3"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error {
	// ниже реализуйте метод
	data, err := os.ReadFile(j.FileInput)
	if err != nil {
		return fmt.Errorf("Ошибка в чтении: %v\n", err.Error())
	}

	var dc models.DockerCompose

	if err := json.Unmarshal(data, &dc); err != nil {
		return fmt.Errorf("ошибка разбора JSON: %v", err)
	}

	yamlData, err := yaml.Marshal(&dc)
	if err != nil {
		return fmt.Errorf("ошибка кодирования в YAML: %v", err)
	}

	if err := os.WriteFile(j.FileOutput, yamlData, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %v", err)
	}

	return nil
}

// Encoding перекодирует файл из YAML в JSON
func (y *YAMLData) Encoding() error {
	// Ниже реализуйте метод
	data, err := os.ReadFile(y.FileInput)
	if err != nil {
		return fmt.Errorf("Ошибка в чтении: %v\n", err.Error())
	}

	var dc models.DockerCompose

	if err := yaml.Unmarshal(data, &dc); err != nil {
		return fmt.Errorf("ошибка разбора YAML: %v", err)
	}

	jsonData, err := json.MarshalIndent(&dc, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка кодирования в JSON: %v", err)
	}

	if err := os.WriteFile(y.FileOutput, jsonData, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %v", err)
	}

	return nil
}
