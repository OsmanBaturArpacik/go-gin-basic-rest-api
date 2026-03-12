package repository

import (
	"awesomeProject/internal/entity"
	"database/sql"
	"fmt"
	"strings"
)

type ProcessRepository interface {
	Search(queryParts map[string]interface{}) ([]entity.Process, error)
}

type processRepository struct {
	db *sql.DB
}

func NewProcessRepository(db *sql.DB) ProcessRepository {
	return &processRepository{db: db}
}

func (r *processRepository) Search(queryParts map[string]interface{}) ([]entity.Process, error) {
	baseSQL := "SELECT id, process_name, is_alive, pid FROM processes"
	var whereClauses []string
	var args []interface{}

	// Dinamik WHERE bloğu oluşturma
	for field, value := range queryParts {
		whereClauses = append(whereClauses, fmt.Sprintf("%s = ?", field))
		args = append(args, value)
	}

	if len(whereClauses) > 0 {
		baseSQL += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	rows, err := r.db.Query(baseSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var processes []entity.Process
	for rows.Next() {
		var p entity.Process
		if err := rows.Scan(&p.ID, &p.ProcessName, &p.IsAlive, &p.PID); err != nil {
			return nil, err
		}
		processes = append(processes, p)
	}

	if processes == nil {
		return []entity.Process{}, nil
	}

	return processes, nil
}
