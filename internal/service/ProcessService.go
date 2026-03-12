package service

import "awesomeProject/internal/model"

type ProcessService interface {
	GetProcessByKQL(id string) (model.SearchProcessQuery, error)
}

type processService struct{} // Private struct

func NewProcessService() ProcessService {
	return &processService{}
}

func (s *processService) GetProcessByKQL(id string) (model.SearchProcessQuery, error) {
	// İş mantığı burada döner
	return model.SearchProcessQuery{ID: 1, Name: "Osman", Email: "osman@example.com"}, nil
}
