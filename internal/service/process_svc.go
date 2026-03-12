package service

import (
	"awesomeProject/internal/model"
	"awesomeProject/internal/repository"
	"fmt"
	"strconv"
	"strings"
)

type ProcessService interface {
	GetProcessesByKQL(kqlQuery string) ([]model.ProcessResponse, error)
}

type processService struct {
	repo repository.ProcessRepository
}

func NewProcessService(repo repository.ProcessRepository) ProcessService {
	return &processService{repo: repo}
}

func (s *processService) GetProcessesByKQL(kqlQuery string) ([]model.ProcessResponse, error) {
	// 1. KQL'i parse et
	filters, err := parseKQL(kqlQuery)
	if err != nil {
		return nil, err
	}

	// 2. Repo'dan Entity'leri çek
	entities, err := s.repo.Search(filters)
	if err != nil {
		return nil, err
	}

	// 3. Mapping: Entity -> Model
	var response []model.ProcessResponse
	for _, e := range entities {
		response = append(response, model.ProcessResponse{
			ID:          e.ID,
			ProcessName: e.ProcessName,
			IsAlive:     e.IsAlive,
			PID:         e.PID,
		})
	}

	if response == nil {
		return []model.ProcessResponse{}, nil
	}

	return response, nil
}

// parseKQL: String'i güvenli bir map'e çevirir ve tipleri ayarlar
func parseKQL(q string) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	if q == "" {
		return result, nil
	}

	// Desteklenen alanlar ve tipleri
	allowedFields := map[string]string{
		"process_name": "string",
		"is_alive":     "bool",
		"pid":          "int",
	}

	parts := strings.Split(q, " AND ")
	for _, part := range parts {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("geçersiz format: %s", part)
		}

		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])

		expectedType, exists := allowedFields[key]
		if !exists {
			return nil, fmt.Errorf("bilinmeyen alan: %s", key)
		}

		// Tip dönüşümleri
		switch expectedType {
		case "string":
			if !strings.HasPrefix(val, "\"") || !strings.HasSuffix(val, "\"") {
				return nil, fmt.Errorf("%s alanı tırnak içinde olmalıdır (örn: \"value\")", key)
			}
			// Başındaki ve sonundaki tırnakları kaldır: "msedge.exe" -> msedge.exe
			result[key] = strings.Trim(val, "\"")
		case "bool":
			b, err := strconv.ParseBool(val)
			if err != nil {
				return nil, fmt.Errorf("%s için geçersiz boolean: %s", key, val)
			}
			result[key] = b
		case "int":
			i, err := strconv.Atoi(val)
			if err != nil {
				return nil, fmt.Errorf("%s için geçersiz integer: %s", key, val)
			}
			result[key] = i
		}
	}

	return result, nil
}
