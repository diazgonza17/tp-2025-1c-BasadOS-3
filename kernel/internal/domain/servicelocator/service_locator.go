package servicelocator

// TODO: Checkear si esto es necesario y como implementarlo
type ServiceLocator interface {
	ReturnCpuService()
	ReturnMemoryService()
	ReturnIoService()
}
