package repository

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
