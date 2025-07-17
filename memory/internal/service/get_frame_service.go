package service

import (
	"context"

	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
	"github.com/sisoputnfrba/tp-golang/memory/cmd/shared"
	"github.com/sisoputnfrba/tp-golang/memory/internal/domain/dto"
)

func GetFrameServiceFactory() *GetFrameService {
	return newGetFrameService(GetPageTableServiceFactory())
}

func newGetFrameService(service *GetPageTableService) *GetFrameService {
	return &GetFrameService{
		getPageTableService: service,
	}
}

type GetFrameService struct {
	getPageTableService *GetPageTableService
}

func (service *GetFrameService) Execute(ctx context.Context, request *dto.GetFrameDto) (*dto.FrameDto, errorhandler.ApiError) {
	pageTableInfo, err := service.getPageTableService.Execute(ctx, request.PID)
	if err != nil {
		return nil, err
	}

	var frameWanted int
	for _, pageEntry := range pageTableInfo.PageEntries {
		if service.pathMatches(pageEntry.Path, request.Entries) {
			pcb, exists := shared.GetRealMemory().GetPCB(request.PID)
			if exists && pcb.Metrics != nil {
				pcb.Metrics.IncrementPageTableAccesses()
			}

			// Verificar que la página esté presente en memoria
			if !pageEntry.Present {
				shared.Logger().Warn("Page fault: Page not present in memory for PID %d, path %v", request.PID, request.Entries)

				if exists && pcb.Metrics != nil {
					pcb.Metrics.IncrementSwapIns()
				}

				frameWanted = -1 // Page fault - la página no está en memoria
			}

			shared.Logger().Debug("Found frame %d for PID %d, path %v", pageEntry.Frame, request.PID, request.Entries)
			frameWanted = pageEntry.Frame
		}
	}

	return &dto.FrameDto{Frame: frameWanted}, nil
}

func (service *GetFrameService) pathMatches(path1, path2 []int) bool {
	if len(path1) != len(path2) {
		return false
	}

	for i := range path1 {
		if path1[i] != path2[i] {
			return false
		}
	}
	return true
}
