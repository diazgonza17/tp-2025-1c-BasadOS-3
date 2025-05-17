package repository

import "github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"

func NewIoRepository(ip string, port int) *IoRepository {
	return &IoRepository{
		ip:   ip,
		port: port,
	}
}

type IoRepository struct {
	port int
	ip   string
}

// TODO: Borrar este metodo
func (repository *IoRepository) IsAvailable() bool {
	return true
}

func (repository *IoRepository) RequestIoOperation(PID, time int) errorhandler.ApiError {
	return nil
}
